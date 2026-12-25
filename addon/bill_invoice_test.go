package arca_test

import (
	"testing"

	arca "github.com/invopop/gobl.ar.arca/addon"
	"github.com/invopop/gobl/bill"
	"github.com/invopop/gobl/cal"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/currency"
	"github.com/invopop/gobl/norm"
	"github.com/invopop/gobl/num"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/pay"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testItemServiceName = "Service Item"

func TestInvoiceCustomerVATStatusNormalization(t *testing.T) {

	t.Run("customer without tax ID sets final consumer", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = nil
		inv.Customer.Ext = tax.Extensions{}
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "5", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	for _, status := range []cbc.Code{"9", "8"} { // Foreign Customer, Foreign Supplier
		t.Run("customer without tax ID keeps foreign status "+status.String(), func(t *testing.T) {
			inv := testInvoiceWithGoods(t)
			inv.Customer.TaxID = nil
			inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyVATStatus: status,
			})
			inv.Customer.Identities = []*org.Identity{
				{
					Code: "55000002053",
					Ext: tax.ExtensionsOf(cbc.CodeMap{
						arca.ExtKeyIdentityType: "80", // CUIT país
					}),
				},
			}
			norm.Normalize(inv, tax.AddonContext(arca.V4))
			assert.Equal(t, status, inv.Customer.Ext.Get(arca.ExtKeyVATStatus))
		})
	}

	t.Run("customer with AR tax ID sets registered VAT responsible", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.Ext = tax.Extensions{}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("customer with foreign tax ID sets foreign customer", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = &tax.Identity{
			Country: "US",
			Code:    "123456789",
		}
		inv.Customer.Ext = tax.Extensions{}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "9", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("customer with existing valid VAT status is preserved", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "6", // Monotributo Responsible - valid for AR tax ID
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("customer with invalid VAT status for AR tax ID is corrected", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// "9" (Foreign Customer) is not valid for AR tax ID
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "9",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Should be corrected to default "1" (Responsable Inscripto)
		assert.Equal(t, "1", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("AR customer with final consumer status is corrected", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// "5" (Consumidor Final) is not valid for AR tax ID - final consumers don't have CUIT
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "5",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Should be corrected to default "1" (Responsable Inscripto)
		assert.Equal(t, "1", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("AR customer with VAT exempt status is preserved", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// "4" (IVA Sujeto Exento) is valid for AR tax ID - exempt organizations have CUIT
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "4",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "4", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("customer with invalid VAT status for foreign tax ID is corrected", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = &tax.Identity{
			Country: "US",
			Code:    "123456789",
		}
		// "1" (Responsable Inscripto) is not valid for foreign tax ID
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Should be corrected to default "9" (Foreign Customer)
		assert.Equal(t, "9", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("customer without tax ID preserves valid uncategorized status", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = nil
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		// "7" (Sujeto No Categorizado) is valid for no tax ID
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "7",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "7", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("foreign customer can be set as foreign supplier", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = &tax.Identity{
			Country: "US",
			Code:    "123456789",
		}
		// "8" (Proveedor del Exterior) is valid for foreign tax ID
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "8",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "8", inv.Customer.Ext.Get(arca.ExtKeyVATStatus).String())
	})

	t.Run("nil customer does not panic", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		inv.Customer = nil
		assert.NotPanics(t, func() {
			norm.Normalize(inv, tax.AddonContext(arca.V4))
		})
	})
}

func TestInvoiceConceptNormalization(t *testing.T) {
	t.Run("only goods sets transaction type to products", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
	})

	t.Run("only services sets transaction type to services", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
	})

	t.Run("default item key (empty) treated as services", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		// Item.Key is empty by default, treated as services
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
	})

	t.Run("mixed goods and services sets transaction type to products and services", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  testItemServiceName,
				Price: num.NewAmount(5000, 2),
				Key:   org.ItemKeyServices,
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Rate:     tax.KeyStandard,
				},
			},
		})
		// For mixed goods/services, we need ordering and payment
		inv.Ordering = testOrdering()
		inv.Payment = testPayment()
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "3", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
	})

	t.Run("nil item defaults to services", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item:     nil, // nil item defaults to services
		})
		// With goods + nil (service), we need ordering and payment for mixed concept
		inv.Ordering = testOrdering()
		inv.Payment = testPayment()
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "3", inv.Tax.Ext.Get(arca.ExtKeyConcept).String()) // mixed goods and services
	})

	t.Run("only nil items sets transaction type to services", func(t *testing.T) {
		inv := testInvoiceStandard(t)
		inv.Lines = []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item:     nil, // nil item defaults to services
			},
		}
		inv.Ordering = testOrdering()
		inv.Payment = testPayment()
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyConcept).String()) // services
	})

	t.Run("existing tax extensions are merged", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax = &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyDocType: "1",
			}),
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("empty lines does not set concept", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Lines = nil
		require.NoError(t, inv.Calculate())
		assert.Empty(t, inv.Tax.Ext.Get(arca.ExtKeyConcept))
	})

	t.Run("nil tax is initialized", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax = nil
		require.NoError(t, inv.Calculate())
		require.NotNil(t, inv.Tax)
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyConcept).String())
	})
}

func TestNormalizeBillInvoiceTaxDocType(t *testing.T) {

	t.Run("nil tax is initialized", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax = nil
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		require.NotNil(t, inv.Tax)
		// With AR customer (VAT status 1 after normalization), should get type A doc type
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("predefined doc type is not modified", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyDocType: "51", // Invoice A with withholding legend
		})
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt (would normally trigger type B)
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Should keep the existing doc type and not change it
		assert.Equal(t, "51", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("proforma invoice type does not set doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeProforma
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Would normally trigger type A
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Proforma is not supported, so no doc type should be set
		assert.Empty(t, inv.Tax.GetExt(arca.ExtKeyDocType))
	})

	t.Run("corrective invoice type does not set doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCorrective
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Would normally trigger type A
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Corrective is not supported, so no doc type should be set
		assert.Empty(t, inv.Tax.GetExt(arca.ExtKeyDocType))
	})

	t.Run("other invoice type does not set doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeOther
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Would normally trigger type A
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Other is not supported, so no doc type should be set
		assert.Empty(t, inv.Tax.GetExt(arca.ExtKeyDocType))
	})

	t.Run("type B proforma does not set doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeProforma
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "5", // Final Consumer - would normally trigger type B
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Proforma is not supported, so no doc type should be set
		assert.Empty(t, inv.Tax.GetExt(arca.ExtKeyDocType))
	})

	t.Run("type C proforma does not set doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeProforma
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Proforma is not supported, so no doc type should be set
		assert.Empty(t, inv.Tax.GetExt(arca.ExtKeyDocType))
	})

	t.Run("empty invoice type is defaulted to standard then sets doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// An empty type is normalized to "standard" by the core bill
		// normalizer before the addon runs, so the doc type is resolved
		// from the standard type and the registered customer VAT status.
		inv.Type = ""
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, bill.InvoiceTypeStandard, inv.Type)
		assert.Equal(t, "1", inv.Tax.GetExt(arca.ExtKeyDocType).String())
	})

	t.Run("customer with nil ext gets normalized then doc type set", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.Extensions{} // nil ext, customer exists with AR tax ID
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Customer normalization runs first and sets VAT status to "1" (AR tax ID)
		// Then doc type normalization sets type A
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("empty string doc type is treated as not set", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyDocType: "", // Empty string
		})
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Empty string is treated as not set, should get doc type
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("standard type A invoice sets doc type 1", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Registered Company - type A
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("credit note type A sets doc type 3", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "3", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("debit note type A sets doc type 2", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("standard type B invoice sets doc type 6", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt Law 19640 - valid for AR, triggers type B
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("credit note type B sets doc type 8", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt Law 19640 - valid for AR, triggers type B
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "8", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("debit note type B sets doc type 7", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt Law 19640 - valid for AR, triggers type B
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "7", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("standard type C invoice sets doc type 11", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "11", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("credit note type C sets doc type 13", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "13", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("debit note type C sets doc type 12", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "12", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("no customer defaults to type B", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer = nil
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("monotax tag takes precedence over VAT status", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Would normally trigger type A
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Tag takes precedence, should get type C
		assert.Equal(t, "11", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})
}

func TestInvoiceDocTypeNormalization(t *testing.T) {

	t.Run("monotax tag sets type C invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{} // Clear doc type
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Even with type A VAT status, tag takes precedence
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "11", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice C
	})

	t.Run("monotax tag sets type C credit note", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "13", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Credit Note C
	})

	t.Run("monotax tag sets type C debit note", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Tags = tax.Tags{List: []cbc.Key{arca.TagMonotax}}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "12", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Debit Note C
	})

	t.Run("VAT status 1 sets type A invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Registered Company
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice A
	})

	t.Run("VAT status 6 sets type A invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "6", // Monotributo Responsible
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice A
	})

	t.Run("VAT status 13 sets type A invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "13", // Social Monotributista
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice A
	})

	t.Run("VAT status 16 sets type A invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "16", // Promoted Independent Worker Monotributista
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice A
	})

	t.Run("VAT status 10 sets type B invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt Law 19640
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice B
	})

	t.Run("VAT status 15 sets type B invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "15", // VAT Not Applicable
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice B
	})

	t.Run("VAT status 5 with no tax ID sets type B invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.TaxID = nil
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "5", // Final Consumer
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice B
	})

	t.Run("VAT status 9 with foreign tax ID sets type B invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.TaxID = &tax.Identity{
			Country: "US",
			Code:    "123456789",
		}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "9", // Foreign Customer
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice B
	})

	t.Run("type A credit note with VAT status 1", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "3", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Credit Note A
	})

	t.Run("type A debit note with VAT status 1", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1",
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Debit Note A
	})

	t.Run("type B credit note with VAT status 10", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt Law 19640
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "8", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Credit Note B
	})

	t.Run("type B debit note with VAT status 15", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "15", // VAT Not Applicable
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "7", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Debit Note B
	})

	t.Run("existing doc type is preserved", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyDocType: "51", // Invoice A with withholding legend
		})
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "10", // VAT Exempt (would normally trigger type B)
		})
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Should keep the existing doc type and not change it
		assert.Equal(t, "51", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("no customer defaults to type B", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer = nil
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice B
	})

	t.Run("customer without extensions gets normalized to type A", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = tax.Extensions{}
		inv.Customer.Ext = tax.Extensions{}
		norm.Normalize(inv, tax.AddonContext(arca.V4))
		// Customer has AR tax ID, so it will be normalized to VAT status "1" (Registered Company)
		// which triggers type A doc type
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String()) // Invoice A
	})
}

func TestInvoiceSeriesValidation(t *testing.T) {
	t.Run("missing series fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = ""
		assertValidationError(t, inv, "series is required")
	})

	t.Run("non-numeric series fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "ABC"
		assertValidationError(t, inv, "series must be a valid number between 1 and 99998")
	})

	t.Run("series with leading zeros is valid", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "00001"
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("series below range fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "0"
		assertValidationError(t, inv, "series must be a valid number between 1 and 99998")
	})

	t.Run("series above range fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "99999"
		assertValidationError(t, inv, "series must be a valid number between 1 and 99998")
	})

	t.Run("series at lower bound is valid", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "1"
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("series at upper bound is valid", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "99998"
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("series with very large number overflows", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Series = "9999999999999999999999999" // number too large for strconv
		assertValidationError(t, inv, "series must be a valid number between 1 and 99998")
	})
}

func TestInvoiceTaxValidation(t *testing.T) {
	t.Run("valid standard invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("missing tax fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		inv.Tax = nil
		require.ErrorContains(t, rules.Validate(inv), "tax is required")
	})

	t.Run("missing doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		inv.Tax.Ext = tax.Extensions{}
		require.ErrorContains(t, rules.Validate(inv), "tax requires 'ar-arca-doc-type' extension")
	})
}

func TestInvoiceCustomerValidation(t *testing.T) {
	t.Run("B2B invoice automatically gets type A with customer", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// With AR customer, should automatically become type A
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "1", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("B2C invoice automatically gets type B without customer", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// Without customer, should automatically become type B
		inv.Customer = nil
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so it can be auto-detected
		require.NoError(t, inv.Calculate())
		assert.Equal(t, "6", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer not required for invoice type B (006)", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer not required for debit note type B (007)", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "7")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer not required for credit note type B (008)", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "8")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer with tax ID is valid", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer with identity and ext is valid for type B", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "6") // Type B
		inv.Customer.TaxID = nil
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("customer without tax ID or identity ext fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = nil
		inv.Customer.Identities = nil
		assertValidationError(t, inv, "must have a tax_id, or an identity with ext 'ar-arca-identity-type'")
	})

	t.Run("customer with identity but no ext fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID = nil
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678", // No ext
			},
		}
		assertValidationError(t, inv, "must have a tax_id, or an identity with ext 'ar-arca-identity-type'")
	})

	t.Run("customer with tax ID but missing code passes addon validation", func(t *testing.T) {
		// The ARCA addon does not enforce tax ID code presence;
		// that is handled by core tax.Identity rules.
		inv := testInvoiceWithGoods(t)
		inv.Customer.TaxID.Code = ""
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("doc type 49 with final consumer VAT status passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, arca.TypeUsedGoodsPurchaseInvoice) // 49
		inv.Customer.TaxID = nil
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "5", // Final Consumer
		})
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("doc type 49 with registered company VAT status fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, arca.TypeUsedGoodsPurchaseInvoice) // 49
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "1", // Registered VAT Company
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "document type 49 (Used Goods Purchase Invoice) requires customer VAT status to be 5 (Final Consumer)")
	})

	t.Run("doc type 49 with monotributo VAT status fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, arca.TypeUsedGoodsPurchaseInvoice) // 49
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "6", // Monotributo Responsible
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "document type 49 (Used Goods Purchase Invoice) requires customer VAT status to be 5 (Final Consumer)")
	})

	t.Run("doc type 49 with foreign customer VAT status fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, arca.TypeUsedGoodsPurchaseInvoice) // 49
		inv.Customer.TaxID = &tax.Identity{
			Country: "US",
			Code:    "123456789",
		}
		inv.Customer.Ext = tax.ExtensionsOf(cbc.CodeMap{
			arca.ExtKeyVATStatus: "9", // Foreign Customer
		})
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "document type 49 (Used Goods Purchase Invoice) requires customer VAT status to be 5 (Final Consumer)")
	})

	t.Run("doc type 49 without customer passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, arca.TypeUsedGoodsPurchaseInvoice) // 49
		inv.Customer = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})
}

func TestInvoiceServiceRequirements(t *testing.T) {
	t.Run("services require ordering with period", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		inv.Ordering = nil
		assertValidationError(t, inv, "ordering is required for services")
	})

	t.Run("services require ordering period", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		inv.Ordering = &bill.Ordering{}
		assertValidationError(t, inv, "ordering period is required for services")
	})

	t.Run("services with valid ordering passes", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("services require payment terms", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		inv.Payment = nil
		assertValidationError(t, inv, "payment is required for services")
	})

	t.Run("services require payment terms object", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		inv.Payment = &bill.PaymentDetails{}
		assertValidationError(t, inv, "payment terms are required for services")
	})

	t.Run("services require payment due dates", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		inv.Payment = &bill.PaymentDetails{
			Terms: &pay.Terms{},
		}
		assertValidationError(t, inv, "payment due dates are required for services")
	})

	t.Run("products do not require ordering or payment", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Ordering = nil
		inv.Payment = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("products with payment due dates fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Payment = testPayment()
		assertValidationError(t, inv, "payment due dates must not be set for goods")
	})

	t.Run("products with payment but no due dates passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Payment = &bill.PaymentDetails{
			Terms: &pay.Terms{
				Notes: "Payment on delivery",
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("products with empty payment passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Payment = &bill.PaymentDetails{}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("mixed goods and services requires ordering and payment", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(1, 0),
			Item: &org.Item{
				Name:  testItemServiceName,
				Price: num.NewAmount(5000, 2),
				Key:   org.ItemKeyServices,
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Rate:     tax.KeyStandard,
				},
			},
		})
		inv.Ordering = nil
		assertValidationError(t, inv, "ordering is required for services")
	})
}

func TestCreditNoteValidation(t *testing.T) {
	t.Run("valid credit note type A", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so it can be auto-detected
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "3", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("valid credit note type B", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so it can be auto-detected
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "8", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})
}

func TestDebitNoteValidation(t *testing.T) {
	t.Run("valid debit note type A", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so it can be auto-detected
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "2", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})

	t.Run("valid debit note type B", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so it can be auto-detected
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "7", inv.Tax.Ext.Get(arca.ExtKeyDocType).String())
	})
}

func TestInvoiceTypeDocTypeValidation(t *testing.T) {
	t.Run("credit note with credit note doc type passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "3") // Credit Note A
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("credit note with standard doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "1") // Standard Invoice A
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invoice type is credit-note but ar-arca-doc-type is not a credit note")
	})

	t.Run("debit note with debit note doc type passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "2") // Debit Note A
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("debit note with standard doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "1") // Standard Invoice A
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invoice type is debit-note but ar-arca-doc-type is not a debit note")
	})

	t.Run("standard invoice with credit note doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "3") // Credit Note A
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ar-arca-doc-type is a credit note but invoice type is not credit-note")
	})

	t.Run("standard invoice with debit note doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "2") // Debit Note A
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "doc type is a debit note but invoice type is not debit-note")
	})

	t.Run("credit note with FCE credit note doc type passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "203") // MiPyMEs Electronic Credit Note (FCE A)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyFCEAnnulment, "N")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("debit note with FCE debit note doc type passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "202") // MiPyMEs Electronic Debit Note (FCE A)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyFCEAnnulment, "N")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})
}

func TestInvoicePrecedingValidation(t *testing.T) {
	t.Run("credit note requires preceding", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Preceding = nil
		assertValidationError(t, inv, "preceding documents are required for credit/debit notes")
	})

	t.Run("debit note requires preceding", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Preceding = nil
		assertValidationError(t, inv, "preceding documents are required for credit/debit notes")
	})

	t.Run("standard invoice does not require preceding", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Preceding = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("credit note with valid preceding passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so normalization sets it to credit note
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyDocType: "1",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("debit note with valid preceding passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so normalization sets it to debit note
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyDocType: "1",
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("credit note with preceding missing doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so normalization sets it to credit note
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
			},
		}
		assertValidationError(t, inv, "preceding document requires 'ar-arca-doc-type' extension")
	})

	t.Run("debit note with preceding missing doc type fails", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so normalization sets it to debit note
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
			},
		}
		assertValidationError(t, inv, "preceding document requires 'ar-arca-doc-type' extension")
	})

	t.Run("credit note with multiple preceding validates all", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = tax.Extensions{} // Clear doc type so normalization sets it to credit note
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyDocType: "1",
				}),
			},
			{
				Series: "1",
				Code:   "101",
				// Missing doc type
			},
		}
		assertValidationError(t, inv, "preceding document requires 'ar-arca-doc-type' extension")
	})

	t.Run("standard invoice with preceding validates doc type", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Preceding = []*org.DocumentRef{
			{
				Series: "1",
				Code:   "100",
				// Missing doc type
			},
		}
		assertValidationError(t, inv, "preceding document requires 'ar-arca-doc-type' extension")
	})
}

func TestValidateFunctionsWithNilValues(t *testing.T) {
	t.Run("validate with nil tax", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Tax = nil
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "tax is required")
	})

	t.Run("validate ordering with nil for services", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		// Need to set concept to "2" (services) to trigger ordering validation
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyConcept, "2")
		inv.Ordering = nil
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "ordering is required for services")
	})

	t.Run("validate payment with nil for services", func(t *testing.T) {
		inv := testInvoiceWithServices(t)
		// Need to set concept to "2" (services) to trigger payment validation
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyConcept, "2")
		inv.Payment = nil
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "payment is required for services")
	})
}

func TestCorrectionDefinitions(t *testing.T) {
	t.Run("correction definitions", func(t *testing.T) {
		ad := tax.AddonForKey(arca.V4)
		require.NotNil(t, ad.Corrections)
		def := ad.Corrections.Def(bill.ShortSchemaInvoice)
		require.NotNil(t, def)
		assert.True(t, def.HasExtension(arca.ExtKeyDocType))
		assert.True(t, def.HasExtension(arca.ExtKeyFCEAnnulment))
		assert.NotNil(t, def.Normalizer)
	})
}

func TestCorrectionNormalize(t *testing.T) {
	t.Run("ignores non-invoice document", func(t *testing.T) {
		ad := tax.AddonForKey(arca.V4)
		def := ad.Corrections.Def(bill.ShortSchemaInvoice)
		require.NotNil(t, def.Normalizer)
		// Should not panic with a non-invoice type.
		def.Normalizer.Normalize("not an invoice")
	})

	t.Run("ignores invoice without preceding", func(_ *testing.T) {
		ad := tax.AddonForKey(arca.V4)
		def := ad.Corrections.Def(bill.ShortSchemaInvoice)
		// Should not panic when Preceding is empty.
		def.Normalizer.Normalize(&bill.CorrectionNormalize{Invoice: &bill.Invoice{}})
	})

	t.Run("handles nil tax on invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		// Simulate a correction normalizer call with nil Tax
		// but with correction options containing a doc-type.
		inv.Tax = nil
		inv.Preceding = []*org.DocumentRef{{
			Code: "1",
			Ext:  tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyDocType: "3"}),
		}}
		err := inv.Correct(
			bill.Credit,
			bill.WithExtension(arca.ExtKeyDocType, "3"),
		)
		require.NoError(t, err)
		assert.Equal(t, cbc.Code("3"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
	})

	t.Run("copies tax extensions to preceding and routes doc-type to invoice", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.Code("1"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("1"), inv.Tax.Ext.Get(arca.ExtKeyConcept))

		err := inv.Correct(
			bill.Credit,
			bill.WithExtension(arca.ExtKeyDocType, "3"), // Credit Note A
		)
		require.NoError(t, err)

		// Original extensions copied to preceding
		pre := inv.Preceding[0]
		assert.Equal(t, cbc.Code("1"), pre.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("1"), pre.Ext.Get(arca.ExtKeyConcept))

		// Invoice doc type updated via correction normalizer
		assert.Equal(t, cbc.Code("3"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
	})

	t.Run("credit note B", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// Clear pre-set doc type so normalizer derives it from customer VAT status
		inv.Tax.Ext = inv.Tax.Ext.Delete(arca.ExtKeyDocType)
		inv.Customer.TaxID = nil
		inv.Customer.Ext = tax.Extensions{}
		inv.Customer.Identities = []*org.Identity{
			{
				Code: "12345678",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					arca.ExtKeyIdentityType: "96", // DNI
				}),
			},
		}
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.Code("6"), inv.Tax.Ext.Get(arca.ExtKeyDocType)) // Invoice B

		err := inv.Correct(
			bill.Credit,
			bill.WithExtension(arca.ExtKeyDocType, "8"), // Credit Note B
		)
		require.NoError(t, err)

		assert.Equal(t, cbc.Code("8"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("6"), inv.Preceding[0].Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("1"), inv.Preceding[0].Ext.Get(arca.ExtKeyConcept))
	})

	t.Run("without doc-type extension copies originals to preceding", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())

		// Correct without providing a doc-type extension
		err := inv.Correct(bill.Credit)
		require.NoError(t, err)

		// Original extensions still copied to preceding
		pre := inv.Preceding[0]
		assert.Equal(t, cbc.Code("1"), pre.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("1"), pre.Ext.Get(arca.ExtKeyConcept))
	})

	t.Run("debit note A", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		require.NoError(t, inv.Calculate())

		err := inv.Correct(
			bill.Debit,
			bill.WithExtension(arca.ExtKeyDocType, "2"), // Debit Note A
		)
		require.NoError(t, err)

		assert.Equal(t, bill.InvoiceTypeDebitNote, inv.Type)
		assert.Equal(t, cbc.Code("2"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("1"), inv.Preceding[0].Ext.Get(arca.ExtKeyDocType))
	})

	t.Run("FCE credit note A with annulment", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		require.NoError(t, inv.Calculate())

		err := inv.Correct(
			bill.Credit,
			bill.WithExtension(arca.ExtKeyDocType, "203"), // FCE Credit Note A
			bill.WithExtension(arca.ExtKeyFCEAnnulment, "S"),
		)
		require.NoError(t, err)

		assert.Equal(t, cbc.Code("203"), inv.Tax.Ext.Get(arca.ExtKeyDocType))
		assert.Equal(t, cbc.Code("S"), inv.Tax.Ext.Get(arca.ExtKeyFCEAnnulment))
		assert.Equal(t, cbc.Code("201"), inv.Preceding[0].Ext.Get(arca.ExtKeyDocType))
		assert.False(t, inv.Preceding[0].Ext.Has(arca.ExtKeyFCEAnnulment))
	})
}

func TestTypeCInvoiceLineTaxesValidation(t *testing.T) {
	t.Run("type C invoice without taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type C invoice with taxes on lines fails", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Rate:     tax.KeyStandard,
			},
		}
		assertValidationError(t, inv, "type C invoices (simplified tax scheme) must not have taxes on lines")
	})

	t.Run("type C debit note without taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "12") // Debit Note C
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type C debit note with taxes on lines fails", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "12") // Debit Note C
		inv.Preceding = testPreceding()
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Rate:     tax.KeyStandard,
			},
		}
		assertValidationError(t, inv, "type C invoices (simplified tax scheme) must not have taxes on lines")
	})

	t.Run("type C credit note without taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "13") // Credit Note C
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type C credit note with taxes on lines fails", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "13") // Credit Note C
		inv.Preceding = testPreceding()
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Rate:     tax.KeyStandard,
			},
		}
		assertValidationError(t, inv, "type C invoices (simplified tax scheme) must not have taxes on lines")
	})

	t.Run("FCE type C invoice without taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "211") // FCE Invoice C
		inv.Payment.Instructions = testInvoiceFCE(t).Payment.Instructions
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("FCE type C invoice with taxes on lines fails", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "211") // FCE Invoice C
		inv.Lines[0].Taxes = tax.Set{
			{
				Category: tax.CategoryVAT,
				Rate:     tax.KeyStandard,
			},
		}
		assertValidationError(t, inv, "type C invoices (simplified tax scheme) must not have taxes on lines")
	})

	t.Run("type A invoice with taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		// Type A invoice (doc type "1") should allow taxes
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type B invoice with taxes on lines passes", func(t *testing.T) {
		inv := testInvoiceSimplified(t)
		// Type B invoice (doc type "6") should allow taxes
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type C invoice with multiple lines without taxes passes", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(2, 0),
			Item: &org.Item{
				Name:  "Another Service",
				Price: num.NewAmount(5000, 2),
				Key:   org.ItemKeyServices,
			},
		})
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type C invoice with taxes on second line fails", func(t *testing.T) {
		inv := testInvoiceTypeC(t)
		inv.Lines = append(inv.Lines, &bill.Line{
			Quantity: num.MakeAmount(2, 0),
			Item: &org.Item{
				Name:  "Another Service",
				Price: num.NewAmount(5000, 2),
				Key:   org.ItemKeyServices,
			},
			Taxes: tax.Set{
				{
					Category: tax.CategoryVAT,
					Rate:     tax.KeyStandard,
				},
			},
		})
		assertValidationError(t, inv, "type C invoices (simplified tax scheme) must not have taxes on lines")
	})
}

func TestInvoiceCurrencyValidation(t *testing.T) {
	t.Run("non-ARS currency without exchange rates", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Currency = currency.USD
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.ErrorContains(t, err, "[GOBL-AR-ARCA-BILL-INVOICE-24] invoice must be in ARS or provide exchange rate for conversion")
	})

	t.Run("non-ARS currency with exchange rates", func(t *testing.T) {
		inv := testInvoiceWithGoods(t)
		inv.Currency = currency.USD
		inv.ExchangeRates = []*currency.ExchangeRate{
			{
				From:   currency.USD,
				To:     "ARS",
				Amount: num.MakeAmount(1050, 0),
			},
		}
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		assert.NoError(t, err)
	})
}

func TestTourismInvoiceTypeT(t *testing.T) {
	t.Run("valid type T invoice (195) passes", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type T invoice without tourism relation fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Tax.Ext = inv.Tax.Ext.Delete(arca.ExtKeyTourismType)
		assertValidationError(t, inv, "tourism invoice requires 'ar-arca-tourism-type' extension")
	})

	t.Run("type T invoice with services does not require ordering or payment", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Lines[0].Item.Key = org.ItemKeyServices
		inv.Ordering = nil
		inv.Payment = nil
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type T debit note (196) is recognized as debit note", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Type = bill.InvoiceTypeDebitNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "196")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type T credit note (197) is recognized as credit note", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "197")
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type T invoice with standard doc type fails type check", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Type = bill.InvoiceTypeCreditNote
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "195") // 195 is an invoice, not a credit note
		inv.Preceding = testPreceding()
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invoice type is credit-note but ar-arca-doc-type is not a credit note")
	})

	t.Run("type T invoice (196) as standard fails type check", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Type = bill.InvoiceTypeStandard
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "196") // 196 is debit note
		require.NoError(t, inv.Calculate())
		err := rules.Validate(inv)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "doc type is a debit note but invoice type is not debit-note")
	})

	t.Run("type T invoice without tourism code on lines fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Lines[0].Taxes[0].Ext = tax.Extensions{}
		assertValidationError(t, inv, "tourism invoice line requires 'ar-arca-tourism-item' extension")
	})

	t.Run("type T invoice without customer addresses fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Customer.Addresses = nil
		assertValidationError(t, inv, "tourism invoice customer requires an address")
	})

	t.Run("type T invoice with non-21% VAT rate fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Lines[0].Taxes[0].Rate = "reduced"
		assertValidationError(t, inv, "tourism invoice line VAT rate must be '5'")
	})

	t.Run("type T invoice with empty line taxes fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Lines[0].Taxes = nil
		assertValidationError(t, inv, "tourism invoice line requires taxes")
	})

	t.Run("type T invoice with discount missing tourism code fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Discounts = []*bill.Discount{
			{Reason: "Promo", Amount: num.MakeAmount(1000, 2)},
		}
		assertValidationError(t, inv, "tourism invoice discount requires 'ar-arca-tourism-item' extension")
	})

	t.Run("type T invoice with discount missing VAT fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Promo",
				Amount: num.MakeAmount(1000, 2),
				Ext:    tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "1"}),
			},
		}
		assertValidationError(t, inv, "tourism invoice discount requires VAT taxes")
	})

	t.Run("type T invoice with discount VAT missing tourism code fails", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Promo",
				Amount: num.MakeAmount(1000, 2),
				Taxes:  tax.Set{{Category: tax.CategoryVAT, Rate: tax.KeyStandard}},
				Ext:    tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "1"}),
			},
		}
		assertValidationError(t, inv, "tourism invoice discount tax requires 'ar-arca-tourism-item' extension")
	})

	t.Run("type T invoice with discount carrying tourism code and VAT passes", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Discounts = []*bill.Discount{
			{
				Reason: "Promo",
				Amount: num.MakeAmount(1000, 2),
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.KeyStandard,
						Ext:      tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "1"}),
					},
				},
				Ext: tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "1"}),
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})

	t.Run("type T invoice with advance passes without tourism code", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{
				{Description: "Deposit", Amount: num.MakeAmount(1000, 2)},
			},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
	})
}

func TestTourismVATRefund(t *testing.T) {
	refundAdvances := func(inv *bill.Invoice) []*pay.Record {
		var out []*pay.Record
		if inv.Payment == nil {
			return out
		}
		for _, a := range inv.Payment.Advances {
			if a.Waiver == arca.WaiverVATRefund {
				out = append(out, a)
			}
		}
		return out
	}
	hotelVAT := func(inv *bill.Invoice) num.Amount {
		sum := num.MakeAmount(0, 2)
		for _, rt := range inv.Totals.Taxes.Category(tax.CategoryVAT).Rates {
			if rt.Ext.Get(arca.ExtKeyTourismItem).In("1", "2") {
				sum = sum.Add(rt.Amount)
			}
		}
		return sum
	}

	t.Run("adds refund advance for accommodation VAT", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		as := refundAdvances(inv)
		require.Len(t, as, 1)
		assert.Equal(t, "21.00", as[0].Amount.String())
		assert.Equal(t, "Reintegro de IVA", as[0].Description)
		assert.Empty(t, inv.Charges)
		assert.Equal(t, "21.00", inv.Totals.Tax.String())
		assert.Equal(t, "121.00", inv.Totals.Payable.String())
		assert.Equal(t, "100.00", inv.Totals.Due.String())
	})

	t.Run("prices include VAT with advance", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Tax.PricesInclude = tax.CategoryVAT
		inv.Lines[0].Item.Price = num.NewAmount(38765432, 2)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{{Description: "Advance", Amount: num.MakeAmount(25000000, 2)}},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		assert.Equal(t, "67278.85", inv.Totals.Tax.String())
		assert.Equal(t, "67278.85", refundAdvances(inv)[0].Amount.String())
		assert.Equal(t, "387654.32", inv.Totals.Payable.String())
		assert.Equal(t, "317278.85", inv.Totals.Advances.String())
		assert.Equal(t, "70375.47", inv.Totals.Due.String())
	})

	t.Run("matches calculated VAT with mixed lines and discounts", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Tax.PricesInclude = tax.CategoryVAT
		inv.Lines[0].Quantity = num.MakeAmount(3, 0)
		inv.Lines[0].Item.Price = num.NewAmount(3333333, 3)
		inv.Lines[0].Discounts = []*bill.LineDiscount{{Percent: num.NewPercentage(75, 3)}}
		inv.Lines = append(inv.Lines,
			&bill.Line{
				Quantity: num.MakeAmount(2, 0),
				Item:     &org.Item{Name: "Room with breakfast", Price: num.NewAmount(12345, 2), Key: org.ItemKeyGoods},
				Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: tax.KeyStandard,
					Ext: tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "2"})}},
			},
			&bill.Line{
				Quantity: num.MakeAmount(1, 0),
				Item:     &org.Item{Name: "Minibar", Price: num.NewAmount(5099, 2), Key: org.ItemKeyGoods},
				Taxes: tax.Set{{Category: tax.CategoryVAT, Rate: tax.KeyStandard,
					Ext: tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "5"})}},
			},
		)
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		as := refundAdvances(inv)
		require.Len(t, as, 1)
		assert.Equal(t, hotelVAT(inv).String(), as[0].Amount.String())
		assert.Equal(t, inv.Totals.Sum.String(), inv.Totals.Payable.String())
		assert.Equal(t, inv.Totals.Sum.Subtract(hotelVAT(inv)).String(), inv.Totals.Due.String())
	})

	t.Run("recalculating keeps a single refund advance", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{{Description: "Deposit", Amount: num.MakeAmount(1000, 2)}},
		}
		require.NoError(t, inv.Calculate())
		inv.Lines[0].Item.Price = num.NewAmount(20000, 2)
		require.NoError(t, inv.Calculate())
		require.NoError(t, inv.Calculate())
		require.Len(t, inv.Payment.Advances, 2)
		as := refundAdvances(inv)
		require.Len(t, as, 1)
		assert.Equal(t, "42.00", as[0].Amount.String())
		assert.Equal(t, "242.00", inv.Totals.Payable.String())
		assert.Equal(t, "190.00", inv.Totals.Due.String())
	})

	t.Run("overrides a provided refund advance", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Payment = &bill.PaymentDetails{
			Advances: []*pay.Record{{Waiver: arca.WaiverVATRefund, Description: "Custom", Amount: num.MakeAmount(100, 2)}},
		}
		require.NoError(t, inv.Calculate())
		require.NoError(t, rules.Validate(inv))
		as := refundAdvances(inv)
		require.Len(t, as, 1)
		assert.Equal(t, "Reintegro de IVA", as[0].Description)
		assert.Equal(t, "21.00", as[0].Amount.String())
		assert.Equal(t, "100.00", inv.Totals.Due.String())
	})

	t.Run("removes the refund advance when no longer refundable", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		require.NoError(t, inv.Calculate())
		require.Len(t, refundAdvances(inv), 1)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "5"})
		require.NoError(t, inv.Calculate())
		assert.Nil(t, inv.Payment)
		assert.Nil(t, inv.Totals.Due)
	})

	t.Run("bypass tag without totals does not fail", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.SetTags(tax.TagBypass)
		assert.NotPanics(t, func() { _ = inv.Calculate() })
	})

	t.Run("no refund advance without accommodation lines", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Lines[0].Taxes[0].Ext = tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyTourismItem: "5"})
		require.NoError(t, inv.Calculate())
		assert.Nil(t, inv.Payment)
		assert.Nil(t, inv.Totals.Due)
	})

	t.Run("leaves other doc types untouched", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "6")
		require.NoError(t, inv.Calculate())
		assert.Nil(t, inv.Payment)
		assert.Nil(t, inv.Totals.Due)
	})

	t.Run("removes the refund advance when no longer type T", func(t *testing.T) {
		inv := testInvoiceTourism(t)
		require.NoError(t, inv.Calculate())
		require.Len(t, refundAdvances(inv), 1)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "6")
		require.NoError(t, inv.Calculate())
		assert.Nil(t, inv.Payment)
		assert.Nil(t, inv.Totals.Due)
	})
}

func TestFCEGoodsDueDates(t *testing.T) {
	t.Run("FCE goods invoice and its credit note with due date pass", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Lines[0].Item.Key = org.ItemKeyGoods
		require.NoError(t, inv.Calculate())
		assert.Equal(t, cbc.Code("1"), inv.Tax.Ext.Get(arca.ExtKeyConcept))
		require.NoError(t, rules.Validate(inv))

		err := inv.Correct(
			bill.Credit,
			bill.WithExtension(arca.ExtKeyDocType, "203"), // FCE Credit Note A
			bill.WithExtension(arca.ExtKeyFCEAnnulment, "N"),
		)
		require.NoError(t, err)
		require.NoError(t, rules.Validate(inv))
	})
}

func TestFCEExtensionsValidation(t *testing.T) {
	t.Run("FCE invoice without transfer fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Payment.Instructions.Ext = tax.Extensions{}
		assertValidationError(t, inv, "FCE invoice requires 'ar-arca-fce-transfer' extension")
	})

	t.Run("FCE invoice without payment instructions fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Payment.Instructions = nil
		assertValidationError(t, inv, "payment instructions are required for FCE invoices")
	})

	t.Run("FCE goods invoice without payment fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Lines[0].Item.Key = org.ItemKeyGoods
		inv.Payment = nil
		assertValidationError(t, inv, "payment is required for FCE invoices")
	})

	t.Run("FCE invoice without credit transfer fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Payment.Instructions.CreditTransfer = nil
		assertValidationError(t, inv, "credit transfer is required for FCE invoices")
	})

	t.Run("FCE invoice without a valid CBU fails", func(t *testing.T) {
		for _, cbu := range []cbc.Code{"", "123", "01700992200000677973701"} {
			inv := testInvoiceFCE(t)
			inv.Payment.Instructions.CreditTransfer[0].Number = cbu
			assertValidationError(t, inv, "a credit transfer number (CBU) of 22 digits is required for FCE invoices")
		}
	})

	t.Run("FCE goods invoice without payment terms fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Lines[0].Item.Key = org.ItemKeyGoods
		inv.Payment.Terms = nil
		assertValidationError(t, inv, "payment terms are required for FCE invoices")
	})

	t.Run("FCE goods invoice without due dates fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Lines[0].Item.Key = org.ItemKeyGoods
		inv.Payment.Terms.DueDates = nil
		assertValidationError(t, inv, "payment due dates are required for FCE invoices")
	})

	t.Run("FCE credit note without payment passes", func(t *testing.T) {
		for _, key := range []cbc.Key{org.ItemKeyGoods, org.ItemKeyServices} {
			inv := testCreditNoteFCE(t)
			inv.Lines[0].Item.Key = key
			inv.Payment = nil
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
		}
	})

	t.Run("FCE credit note without annulment fails", func(t *testing.T) {
		inv := testCreditNoteFCE(t)
		inv.Tax.Ext = inv.Tax.Ext.Delete(arca.ExtKeyFCEAnnulment)
		assertValidationError(t, inv, "FCE credit/debit note requires 'ar-arca-fce-annulment' extension")
	})

	t.Run("valid transfer values pass", func(t *testing.T) {
		for _, code := range []cbc.Code{"SCA", "ADC"} {
			inv := testInvoiceFCE(t)
			inv.Payment.Instructions.Ext = tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyFCETransfer: code})
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
		}
	})

	t.Run("invalid transfer value fails", func(t *testing.T) {
		inv := testInvoiceFCE(t)
		inv.Payment.Instructions.Ext = tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyFCETransfer: "XXX"})
		assertValidationError(t, inv, "'ar-arca-fce-transfer' extension must be a valid code")
	})

	t.Run("valid annulment values pass", func(t *testing.T) {
		for _, code := range []cbc.Code{"S", "N"} {
			inv := testCreditNoteFCE(t)
			inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyFCEAnnulment, code)
			require.NoError(t, inv.Calculate())
			require.NoError(t, rules.Validate(inv))
		}
	})

	t.Run("invalid annulment value fails", func(t *testing.T) {
		inv := testCreditNoteFCE(t)
		inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyFCEAnnulment, "X")
		assertValidationError(t, inv, "'ar-arca-fce-annulment' extension must be a valid code")
	})
}

// Helper functions

func assertValidationError(t *testing.T, inv *bill.Invoice, expected string) {
	t.Helper()
	require.NoError(t, inv.Calculate())
	err := rules.Validate(inv)
	require.ErrorContains(t, err, expected)
}

func testInvoiceStandard(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := &bill.Invoice{
		Addons: tax.WithAddons(arca.V4),
		Type:   bill.InvoiceTypeStandard,
		Series: "1",
		Code:   "123",
		Tax: &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyDocType: "1",
			}),
		},
		Supplier: &org.Party{
			Name: "Test Supplier",
			TaxID: &tax.Identity{
				Country: "AR",
				Code:    "30500010912", // Valid company CUIT
			},
		},
		Customer: &org.Party{
			Name: "Test Customer",
			TaxID: &tax.Identity{
				Country: "AR",
				Code:    "20172543597", // Valid individual CUIL
			},
		},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Test Item",
					Price: num.NewAmount(10000, 2),
					Unit:  org.UnitPackage,
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.KeyStandard,
					},
				},
			},
		},
	}
	return inv
}

func testInvoiceWithGoods(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceStandard(t)
	inv.Lines[0].Item.Key = org.ItemKeyGoods
	return inv
}

func testInvoiceWithServices(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceStandard(t)
	inv.Lines[0].Item.Key = org.ItemKeyServices
	inv.Ordering = testOrdering()
	inv.Payment = testPayment()
	return inv
}

func testInvoiceSimplified(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceWithGoods(t)
	// B2C invoice: no customer (doc type will be set automatically by scenario)
	inv.Customer = nil
	inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "6")
	return inv
}

func testInvoiceTypeC(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := &bill.Invoice{
		Addons: tax.WithAddons(arca.V4),
		Series: "1",
		Code:   "123",
		Tax: &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyDocType: "11", // Invoice C (monotributo)
			}),
		},
		Supplier: &org.Party{
			Name: "Test Supplier Monotributo",
			TaxID: &tax.Identity{
				Country: "AR",
				Code:    "20172543597",
			},
		},
		Customer: &org.Party{
			Name: "Test Customer",
			TaxID: &tax.Identity{
				Country: "AR",
				Code:    "30500010912",
			},
		},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  testItemServiceName,
					Price: num.NewAmount(10000, 2),
					Key:   org.ItemKeyServices,
				},
				// No taxes for type C invoices
			},
		},
		Ordering: testOrdering(),
		Payment:  testPayment(),
	}
	inv.SetTags(arca.TagMonotax) // Type C uses monotax tag
	return inv
}

func testOrdering() *bill.Ordering {
	return &bill.Ordering{
		Period: &cal.Period{
			Start: cal.NewDate(2024, 1, 1),
			End:   cal.NewDate(2024, 1, 31),
		},
	}
}

func testPayment() *bill.PaymentDetails {
	return &bill.PaymentDetails{
		Terms: &pay.Terms{
			DueDates: []*pay.DueDate{
				{
					Date:   cal.NewDate(2024, 2, 15),
					Amount: num.NewAmount(10000, 2),
				},
			},
		},
	}
}

func testInvoiceTourism(t *testing.T) *bill.Invoice {
	t.Helper()
	return &bill.Invoice{
		Addons: tax.WithAddons(arca.V4),
		Type:   bill.InvoiceTypeStandard,
		Series: "1",
		Code:   "123",
		Tax: &bill.Tax{
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyDocType:     "195",
				arca.ExtKeyTourismType: "1",
			}),
		},
		Supplier: &org.Party{
			Name: "Test Hotel",
			TaxID: &tax.Identity{
				Country: "AR",
				Code:    "30500010912",
			},
		},
		Customer: &org.Party{
			Name: "Foreign Tourist",
			TaxID: &tax.Identity{
				Country: "US",
				Code:    "123456789",
			},
			Addresses: []*org.Address{
				{
					Street:   "5th Avenue 100",
					Locality: "New York",
					Country:  "US",
				},
			},
		},
		Lines: []*bill.Line{
			{
				Quantity: num.MakeAmount(1, 0),
				Item: &org.Item{
					Name:  "Hotel Room",
					Price: num.NewAmount(10000, 2),
					Key:   org.ItemKeyGoods,
				},
				Taxes: tax.Set{
					{
						Category: tax.CategoryVAT,
						Rate:     tax.KeyStandard,
						Ext: tax.ExtensionsOf(cbc.CodeMap{
							arca.ExtKeyTourismItem: "1",
						}),
					},
				},
			},
		},
	}
}

func testInvoiceFCE(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceWithServices(t)
	inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "201")
	inv.Payment.Instructions = &pay.Instructions{
		Key:            pay.MeansKeyCreditTransfer,
		CreditTransfer: []*pay.CreditTransfer{{Number: "0170099220000067797370"}},
		Ext:            tax.ExtensionsOf(cbc.CodeMap{arca.ExtKeyFCETransfer: "SCA"}),
	}
	return inv
}

func testCreditNoteFCE(t *testing.T) *bill.Invoice {
	t.Helper()
	inv := testInvoiceWithServices(t)
	inv.Type = bill.InvoiceTypeCreditNote
	inv.Tax.Ext = inv.Tax.Ext.Set(arca.ExtKeyDocType, "203").Set(arca.ExtKeyFCEAnnulment, "N")
	inv.Preceding = testPreceding()
	return inv
}

func testPreceding() []*org.DocumentRef {
	return []*org.DocumentRef{
		{
			Series: "1",
			Code:   "100",
			Ext: tax.ExtensionsOf(cbc.CodeMap{
				arca.ExtKeyDocType: "1",
			}),
		},
	}
}
