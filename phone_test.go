package ruta_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta"
)

func TestPhoneFormatNormalizesWhateverWasTyped(t *testing.T) {
	f := ruta.PhoneUkraine
	for _, raw := range []string{"+380501234567", "+38 (050) 123-45-67", "050 123 45 67", "501234567", "380501234567"} {
		got, ok := f.Normalize(raw)
		require.True(t, ok, raw)
		require.Equal(t, "+380501234567", got, raw)
	}
	for _, raw := range []string{"", "50123", "+3805012345678", "abc"} {
		_, ok := f.Normalize(raw)
		require.False(t, ok, raw)
	}
	require.Equal(t, "50 123 45 67", f.Format("+380501234567"))
	require.Equal(t, "50 12", f.Format("5012"))
	require.Equal(t, "5", f.Format("05"), "a leading trunk 0 is dropped while typing")
	got, ok := f.Normalize("+380012345678")
	require.True(t, ok, "after the country code a 0 is a digit, not a trunk prefix")
	require.Equal(t, "+380012345678", got)
	require.Equal(t, "01 234 56 78", f.Format(f.Format("+380012345678")), "formatting a shown number again keeps it")
	require.Equal(t, 9, f.Digits())
}

func TestPhoneInputRendersPrefixAndFormattedValue(t *testing.T) {
	ctx := ruta.WithLocale(context.Background(), ruta.Ukrainian)
	html := render(t, ctx, ruta.PhoneInput(ruta.PhoneInputProps{
		FieldProps: ruta.FieldProps{Name: "phone", Label: "Телефон", Required: true},
		Format:     ruta.PhoneUkraine,
		Value:      "+380501234567",
	}))
	require.Contains(t, html, `+380</span>`)
	require.Contains(t, html, `value="50 123 45 67"`)
	require.Contains(t, html, `autocomplete="tel-national"`)
	require.Contains(t, html, `data-incomplete="Введіть усі 9 цифр після +380"`)
	require.Contains(t, html, `aria-describedby="phone-prefix phone-phone-err"`)
}

func TestPhoneInputBindsToASignal(t *testing.T) {
	html := render(t, context.Background(), ruta.PhoneInput(ruta.PhoneInputProps{
		FieldProps: ruta.FieldProps{ID: "e_phone", Name: "phone", Label: "Phone"},
		Format:     ruta.PhoneUkraine,
		Bind:       "e_phone",
	}))
	require.Contains(t, html, `data-bind="e_phone"`)
	require.NotContains(t, html, `value=`)
}
