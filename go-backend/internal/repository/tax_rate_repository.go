package repository

import (
	"errors"
	"regexp"
	"strings"

	"commerce-platform/internal/domain/taxrate"
	"commerce-platform/internal/pkg/checkoutaddress"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TaxRateRepository reads tax rules used by checkout and tax calculation.
type TaxRateRepository struct {
	db *gorm.DB
}

func NewTaxRateRepository(db *gorm.DB) *TaxRateRepository {
	return &TaxRateRepository{db: db}
}

func (r *TaxRateRepository) WithTx(tx *gorm.DB) *TaxRateRepository {
	return &TaxRateRepository{db: tx}
}

// FindTaxRateByID 根据ID查找税率
func (r *TaxRateRepository) FindTaxRateByID(id uint) (*taxrate.TaxRate, error) {
	var tr taxrate.TaxRate
	err := r.db.First(&tr, id).Error
	if err != nil {
		return nil, err
	}
	return &tr, nil
}

// FindTaxRateByLocation 根据国家、州省和邮编查找税率，保留给没有城市字段的调用方。
func (r *TaxRateRepository) FindTaxRateByLocation(country, state string, postalCodes ...string) (*taxrate.TaxRate, error) {
	return r.FindTaxRateByLocationWithCity(country, state, "", postalCodes...)
}

// FindTaxRateByLocationWithCity matches the most specific enabled rule and
// falls back from postal code to city, state, and country defaults.
func (r *TaxRateRepository) FindTaxRateByLocationWithCity(country, state, city string, postalCodes ...string) (*taxrate.TaxRate, error) {
	country = strings.ToUpper(strings.TrimSpace(country))
	state = strings.ToUpper(strings.TrimSpace(state))
	city = strings.ToUpper(strings.TrimSpace(city))
	parent := taxrate.ParentTaxRegionForCheckoutSubdivision(country, state)
	postalCode := ""
	if len(postalCodes) > 0 {
		postalCode = strings.ToUpper(strings.TrimSpace(postalCodes[0]))
	}
	postalColumn := "UPPER(COALESCE(postal_code, ''))"
	district := checkoutaddress.FiveDigitUSPostalDistrict(country, postalCode)
	if country == "GB" || country == "NL" {
		postalCode = strings.ReplaceAll(postalCode, " ", "")
		postalColumn = "REPLACE(" + postalColumn + ", ' ', '')"
		if match := fullPostalCodeWithDistrictByCountry[country].FindStringSubmatch(postalCode); match != nil {
			district = match[1]
		}
	}

	exactPostalCodes := checkoutaddress.EquivalentCheckoutPostalCodeFormats(country, postalCode)
	lookupPostal := postalCode
	if district != "" {
		lookupPostal = district
	}
	taxLocality, err := checkoutaddress.UniqueAdministrativeTaxLocalityForPostalCode(country, state, lookupPostal)
	if err != nil {
		return nil, err
	}
	// Empty fields are wildcards. A populated city, state or postal field must
	// match before the rule participates in ordering, including country defaults.
	// Rank complete postcodes above postal districts, then city and subdivision.
	order := clause.OrderBy{Expression: clause.Expr{
		SQL: "CASE WHEN " + postalColumn + " <> '' AND " + postalColumn + " IN ? THEN 2 WHEN " + postalColumn + " <> '' THEN 1 ELSE 0 END DESC, " +
			"CASE WHEN COALESCE(city, '') <> '' AND UPPER(city) = ? THEN 2 WHEN COALESCE(city, '') <> '' THEN 1 ELSE 0 END DESC, " +
			"CASE WHEN COALESCE(state, '') <> '' AND state = ? THEN 2 WHEN COALESCE(state, '') <> '' THEN 1 ELSE 0 END DESC, priority DESC, id ASC",
		Vars: []interface{}{exactPostalCodes, city, state},
	}}
	var matched taxrate.TaxRate
	err = r.db.Where("country = ? AND enabled = ?", country, true).
		Where("COALESCE(state, '') IN ?", []string{state, parent, ""}).
		Where("UPPER(COALESCE(city, '')) IN ?", []string{city, strings.ToUpper(taxLocality), ""}).
		Where(postalColumn+" IN ?", append(exactPostalCodes, district, "")).
		Clauses(order).Take(&matched).Error
	if err != nil {
		return nil, err
	}
	return &matched, nil
}

// These postal catalogs publish outward codes (GB) and four-digit areas (NL).
// A full address has exactly one such district; LU10 must never match LU1.
var fullPostalCodeWithDistrictByCountry = map[string]*regexp.Regexp{
	"GB": regexp.MustCompile(`^([A-Z]{1,2}[0-9][A-Z0-9]?|GIR)[0-9][A-Z]{2}$`),
	"NL": regexp.MustCompile(`^([1-9][0-9]{3})[A-Z]{2}$`),
}

func (r *TaxRateRepository) ListPublicTaxRatesWithoutPostalConditions() ([]taxrate.TaxRate, error) {
	var rates []taxrate.TaxRate
	err := r.db.Where("enabled = ? AND COALESCE(postal_code, '') = ''", true).
		Order("country, state, priority DESC, id").Find(&rates).Error
	return rates, err
}

// FindAllTaxRates 查找所有税率
func (r *TaxRateRepository) FindAllTaxRates(enabledOnly bool) ([]taxrate.TaxRate, error) {
	var rates []taxrate.TaxRate
	query := r.db.Order("country ASC, state ASC, postal_code ASC, priority DESC, id ASC")
	if enabledOnly {
		query = query.Where("enabled = ?", true)
	}
	err := query.Find(&rates).Error
	return rates, err
}

// CreateTaxRate saves a checkout rule and preserves an explicitly disabled
// state despite the database default that activates new rules.
func (r *TaxRateRepository) CreateTaxRate(rate *taxrate.TaxRate) error {
	if rate == nil {
		return errors.New("tax rate is required")
	}
	enabled := rate.Enabled
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rate).Error; err != nil {
			return err
		}
		if enabled {
			return nil
		}
		return tx.Model(&taxrate.TaxRate{}).Where("id = ?", rate.ID).Update("enabled", false).Error
	})
	if err == nil {
		rate.Enabled = enabled
	}
	return err
}

// UpdateTaxRate replaces the editable fields while retaining fields owned by
// other tax workflows and applying the normal tax-rate persistence checks.
func (r *TaxRateRepository) UpdateTaxRate(rate *taxrate.TaxRate) error {
	if rate == nil || rate.ID == 0 {
		return errors.New("tax rate with an ID is required")
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		var savedRate taxrate.TaxRate
		if err := tx.First(&savedRate, rate.ID).Error; err != nil {
			return err
		}
		savedRate.Name = rate.Name
		savedRate.Country = rate.Country
		savedRate.State = rate.State
		savedRate.City = rate.City
		savedRate.PostalCode = rate.PostalCode
		savedRate.RateDecimal = rate.RateDecimal
		savedRate.Priority = rate.Priority
		savedRate.Enabled = rate.Enabled
		if err := tx.Save(&savedRate).Error; err != nil {
			return err
		}
		*rate = savedRate
		return nil
	})
}

// DeleteTaxRate soft-deletes a checkout rule so it remains recoverable for
// audits while disappearing from all active tax lookups.
func (r *TaxRateRepository) DeleteTaxRate(id uint) error {
	result := r.db.Delete(&taxrate.TaxRate{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
