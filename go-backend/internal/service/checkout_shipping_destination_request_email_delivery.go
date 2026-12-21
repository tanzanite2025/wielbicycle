package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"commerce-platform/internal/domain/outbox"
	"commerce-platform/internal/domain/product"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/repository"
)

const CheckoutShippingDestinationEmailRequested = "checkout.shipping_destination_email_requested"

type CheckoutShippingDestinationRequest struct {
	Country    string `json:"country" binding:"required,iso3166_1_alpha2|eq=XK"`
	Region     string `json:"region" binding:"max=120"`
	City       string `json:"city" binding:"max=120"`
	PostalCode string `json:"postal_code" binding:"max=32"`
	ReplyEmail string `json:"reply_email" binding:"required,email,max=254"`
	RequestID  string `json:"request_id" binding:"required,uuid"`
}

type checkoutShippingDestinationEmail struct {
	Destination CheckoutShippingDestinationRequest `json:"destination"`
	Products    []string                           `json:"products"`
}

func QueueCheckoutShippingDestinationRequest(ctx context.Context, repo *repository.OutboxRepository, userID uint, request CheckoutShippingDestinationRequest, items []product.CartItem) error {
	details := checkoutShippingDestinationEmail{Destination: request}
	for _, item := range items {
		description := fmt.Sprintf("Product %d", item.ProductID)
		if item.Product != nil {
			description += " " + item.Product.Name
		}
		if item.Variant != nil {
			description += " (" + item.Variant.SKU + ")"
		}
		details.Products = append(details.Products, fmt.Sprintf("%s × %d", description, item.Quantity))
	}
	payload, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return repo.WithContext(ctx).CreateEvent(&outbox.Event{
		EventKey:  fmt.Sprintf("checkout.destination:%d:%s", userID, request.RequestID),
		EventType: CheckoutShippingDestinationEmailRequested, AggregateType: "checkout_destination", AggregateID: request.RequestID,
		Payload: payload, AvailableAt: time.Now().UTC(),
	})
}

func NewCheckoutShippingDestinationEmailDeliveryHandler(settings *SettingService, sender email.EmailService) OutboxEventHandler {
	return func(ctx context.Context, event outbox.Event) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if sender == nil || settings == nil {
			return errors.New("shipping destination email delivery unavailable")
		}
		var details checkoutShippingDestinationEmail
		if err := json.Unmarshal(event.Payload, &details); err != nil {
			return err
		}
		site, err := settings.GetSiteSettings("en")
		if err != nil {
			return err
		}
		recipient, err := mail.ParseAddress(strings.TrimSpace(site.ContactEmail))
		if err != nil {
			return errors.New("configure the site contact email for shipping destination requests")
		}
		d := details.Destination
		body := fmt.Sprintf("Request: %s\nCountry: %s\nState / province: %s\nCity: %s\nPostal code: %s\nReply to: %s\nCart: %s", d.RequestID, d.Country, d.Region, d.City, d.PostalCode, d.ReplyEmail, strings.Join(details.Products, ", "))
		return sender.SendEmail([]string{recipient.Address}, "Shipping destination coverage request", body)
	}
}
