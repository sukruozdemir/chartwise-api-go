package utils

// Validator provides validation utility functions
type Validator struct{}

// NewValidator creates a new Validator instance
func NewValidator() *Validator {
	return &Validator{}
}

// IsValidExchangeType checks if the type is a valid exchange type
func (v *Validator) IsValidExchangeType(typ string) bool {
	return typ == "" || typ == "spot" || typ == "swap"
}

// IsValidQuoteCurrency checks if the quote currency is valid (USDT only for now)
func (v *Validator) IsValidQuoteCurrency(quote string) bool {
	return quote == "USDT"
}

// IsActiveMarket checks if a market is active
func (v *Validator) IsActiveMarket(active bool) bool {
	return active
}
