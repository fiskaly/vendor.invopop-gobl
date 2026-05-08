package org

import (
	"context"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/tax"
	"github.com/invopop/gobl/uuid"
	"github.com/invopop/validation"
)

// Registration is used in countries that require additional information to be associated
// with a company usually related to a specific registration office.
// The definition found here is based on the details required for spain.
// If your country requires additional fields, please let us know.
type Registration struct {
	uuid.Identify
	Label    string        `json:"label,omitempty" jsonschema:"title=Label,example=Registration"`
	Capital  *num.Amount   `json:"capital,omitempty" jsonschema:"title=Capital"`
	Currency currency.Code `json:"currency,omitempty" jsonschema:"title=Currency"`
	Office   string        `json:"office,omitempty" jsonschema:"title=Office"`
	Book     string        `json:"book,omitempty" jsonschema:"title=Book"`
	Volume   string        `json:"volume,omitempty" jsonschema:"title=Volume"`
	Sheet    string        `json:"sheet,omitempty" jsonschema:"title=Sheet"`
	Section  string        `json:"section,omitempty" jsonschema:"title=Section"`
	Page     string        `json:"page,omitempty" jsonschema:"title=Page"`
	Entry    string        `json:"entry,omitempty" jsonschema:"title=Entry"`
	Other    string        `json:"other,omitempty" jsonschema:"title=Other"`
	// LiquidationState indicates whether the company is in liquidation. Used by
	// Italian FatturaPA as <StatoLiquidazione> with values "LS" (in liquidation)
	// or "LN" (not in liquidation).
	LiquidationState string `json:"liquidation_state,omitempty" jsonschema:"title=Liquidation State"`
	// SoleShareholder indicates the company's shareholder configuration. Used by
	// Italian FatturaPA as <SocioUnico> with values "SU" (sole shareholder) or
	// "SM" (multiple shareholders).
	SoleShareholder string `json:"sole_shareholder,omitempty" jsonschema:"title=Sole Shareholder"`
}

// Normalize ensures the registration is in a canonical format.
func (r *Registration) Normalize() {
	if r == nil {
		return
	}
	uuid.Normalize(&r.UUID)
	r.Label = cbc.NormalizeString(r.Label)
	r.Office = cbc.NormalizeString(r.Office)
	r.Book = cbc.NormalizeString(r.Book)
	r.Volume = cbc.NormalizeString(r.Volume)
	r.Sheet = cbc.NormalizeString(r.Sheet)
	r.Section = cbc.NormalizeString(r.Section)
	r.Page = cbc.NormalizeString(r.Page)
	r.Entry = cbc.NormalizeString(r.Entry)
	r.Other = cbc.NormalizeString(r.Other)
	r.LiquidationState = cbc.NormalizeString(r.LiquidationState)
	r.SoleShareholder = cbc.NormalizeString(r.SoleShareholder)
}

// Validate ensures the registration looks valid.
func (r *Registration) Validate() error {
	return r.ValidateWithContext(context.Background())
}

// ValidateWithContext ensures the registration looks valid inside the provided context.
func (r *Registration) ValidateWithContext(ctx context.Context) error {
	return tax.ValidateStructWithContext(ctx, r,
		validation.Field(&r.UUID),
		validation.Field(&r.Label),
		validation.Field(&r.Capital),
		validation.Field(&r.Currency),
		validation.Field(&r.Office),
		validation.Field(&r.Book),
		validation.Field(&r.Volume),
		validation.Field(&r.Sheet),
		validation.Field(&r.Section),
		validation.Field(&r.Page),
		validation.Field(&r.Entry),
	)
}
