# Google Merchant API integration and stepwise verification guide

## Purpose

This guide defines the field mapping and verification steps for the Google Merchant integration in this repository. It is the acceptance checklist for the current repair work.

The integration stores channel-specific offer settings in `google_merchant_offers`. Product and SKU records remain the source of catalog content and identifiers. A Google API success means that Google accepted the product input. Google processing and approval are reported separately by the processed-products API.

## Google Merchant API contract

The current `products_v1` discovery schema defines `ProductInput` fields including `offerId`, `contentLanguage`, `feedLabel`, `productAttributes`, and `dataSource` as a request parameter. It does not define a `targetCountry` field. The `products.list` method has pagination parameters and no data-source filter. Its `Product` response includes `dataSource`.

The `datasources_v1` schema exposes `primaryProductDataSource.countries`, `feedLabel`, and `contentLanguage`. If a data source specifies countries, the integration confirms that an offer's locally selected target country is included. If the source specifies feed label and content language, an offer must match that immutable pair. When countries are omitted, the source has no explicit country allowlist and the offer's target country remains a local market label.

Google schema references:

- [Products API discovery schema](https://merchantapi.googleapis.com/$discovery/rest?version=products_v1)
- [Data sources API discovery schema](https://merchantapi.googleapis.com/$discovery/rest?version=datasources_v1)
- [List processed products and product issues](https://developers.google.com/merchant/api/guides/products/list-products-data-issues)

## Field mapping

| Local field or source | Merchant API mapping | Requirement |
| --- | --- | --- |
| Merchant Account ID | Account in the request path | Normalize the numeric ID before calling Google. |
| Data Source ID | `dataSource=accounts/{account}/dataSources/{id}` | Read the source's configured countries before submitting. |
| Offer ID | `offerId` | Keep stable with content language and feed label for updates and removals. |
| Content language | `contentLanguage` | Lowercase language code. |
| Feed label | `feedLabel` | Preserve as the Google product identity component. It may be a country code or a custom label. |
| Target country | No `ProductInput` field | Validate that the selected country is present when the primary data source defines a country allowlist. |
| Product description and visible image | `productAttributes.description` and `productAttributes.imageLink` | Load product media when reading an offer from the database. |
| SKU manufacturer identifier | `productAttributes.mpn` | Use the SKU value first, then the product value. A channel value can override the catalog default. |
| SKU standard identifier | `productAttributes.gtins` | Use a valid GS1 value from the SKU first, then the product. Validate the check digit before using a catalog default. |
| Product merchant identifier | No automatic GTIN or MPN mapping | Its meaning differs from GTIN and manufacturer part number. Keep it separate. |
| Variant display-price snapshot | Used to convert the catalog price to the offer currency | Hydrate the non-persistent snapshot after loading the variant. An explicit price override takes precedence. |
| Processed product data source | `Product.dataSource` in list response | Filter each API page to the configured data source and preserve Google's page token. |
| Product processing status and issues | `productStatus` | Show approval status and issue description, severity, resolution, and affected countries. |

## Expected user flow and status semantics

1. Configure OAuth and connect a Google account with access to the Merchant Center account.
2. Save the Merchant Account ID, primary Data Source ID, and storefront base URL.
3. Confirm the offer's target country is configured on that data source.
4. Create or edit an offer for one SKU, using catalog MPN and GTIN defaults where available.
5. Run local validation. It checks catalog data and URLs. It does not submit the product to Google.
6. Submit the offer. A successful response records that Google accepted the product input.
7. Query processed products to read Google's processing and approval status. A submitted product may still be pending or have issues.

`sync_status = synced` means that the product input request succeeded. The admin interface labels this state “已提交”. It does not mean that Google approved the product. The processed product response owns approval and issue details.

## Stepwise verification checklist

### Step 1, source data loading

- [x] Offer reads used by validation and sync preload visible product images.
- [x] Offer reads hydrate the variant's current display-price snapshot.
- [x] A database-backed validation succeeds with a visible product image and a valid cross-currency snapshot.
- [x] A missing visible image or unavailable currency conversion produces a specific local validation error before the Google write request.

### Step 2, product identifier mapping

- [x] An empty offer MPN defaults to the SKU manufacturer identifier, then the product manufacturer identifier.
- [x] An empty offer GTIN defaults to a valid GS1 SKU standard identifier, then a valid product standard identifier.
- [x] A false `identifier_exists` value suppresses catalog defaults and rejects explicitly supplied GTIN or MPN.
- [x] GTIN values require a valid GS1 check digit.
- [x] The product merchant identifier is never sent as GTIN or MPN.

### Step 3, target market and data source

- [x] The configured primary data source is read through the Merchant API.
- [x] If the primary data source defines countries, its country list includes the offer target country.
- [x] If the primary data source fixes feed label and content language, both offer values match the configured pair.
- [x] The request uses the selected data source, feed label, and content language. No unsupported `targetCountry` JSON property is sent.
- [x] A mismatch is shown as an actionable connection or offer error.

### Step 4, remote products and pagination

- [x] Each processed-products response page is filtered by its `dataSource` value.
- [x] The response's `nextPageToken` is preserved after filtering.
- [x] Products from another data source do not appear in the configured channel list.

### Step 5, processing status and issue diagnosis

- [x] A successful `productInputs:insert` records “submitted” state.
- [x] Processed-product status remains a separate state from submission.
- [x] The UI exposes useful Google issue details and affected countries rather than only an issue count.

### Step 6, regression and build verification

- [x] Run focused repository and service tests for database loading, identifiers, data-source validation, pagination filtering, and status rendering.
- [x] Run the admin typecheck and production build.
- [x] Record any Google-account or environment-only checks that cannot run with the repository's local fixtures.

## Current implementation notes

The offer repository previously loaded only `Product` and `Variant`. `Product.Media` is a separate relation, and display-price snapshots are explicitly non-persistent fields. The validation and sync paths reread offers through this repository.

The product input builder previously copied GTIN and MPN only from the offer row. Its GTIN check verified digits and length but not the GS1 check digit. The repository already contains a GTIN check-digit validator used by catalog validation.

The remote products endpoint returns all products visible in a Merchant Center account. The response contains a data-source resource name, so the integration must filter returned pages itself while continuing pagination.

The admin view previously showed the number of remote issues without the issue text. Local `synced` state was set after a successful product-input response and was not reconciled with Google's later processed-product status.

Primary data source settings are cached in the service process for three minutes to avoid an extra source lookup for every offer during a full reconciliation. A change made directly in Merchant Center may take up to three minutes to be reflected in the next offer submission.

## Verification results

The current Google API discovery documents were read directly during this change. `ProductInput` has no `targetCountry` property, `products.list` has no data-source filter parameter, and processed products expose their `dataSource`. The primary data source exposes optional `countries`, `feedLabel`, and `contentLanguage` settings.

All Merchant-focused service tests passed with `go test ./internal/service -run GoogleMerchant -count=1`. The repository package passed as part of `go test ./internal/service ./internal/repository`. The full service package currently has two unrelated failures in `TestWebsiteNameServiceUsesGeneratedDefaultsWhenLocaleHasNoSettings` and `TestWebsiteNameServiceIgnoresEmptySeedRowsWhenUsingGeneratedDefaults`. The current workspace contains separate edits to the WebsiteName defaults and tests, and those expectations still differ.

The admin application passed `npm run typecheck` and `npm run build`. `git diff --check` passed.

Mocked service tests verified product input submission, data source country and identity checks, database image and currency-snapshot loading, identifier defaults and GS1 validation, and remote-page filtering with its pagination token. No authenticated Merchant Center credentials were available for a live account write or read.
