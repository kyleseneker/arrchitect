package v1alpha1

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFieldValue_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
		want string
	}{
		{"nil raw returns null", nil, "null"},
		{"string value", []byte(`"hello"`), `"hello"`},
		{"number value", []byte(`42`), `42`},
		{"bool value", []byte(`true`), `true`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fv := FieldValue{Raw: tt.raw}
			data, err := fv.MarshalJSON()
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(data))
		})
	}
}

func TestFieldValue_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantNil bool
		wantRaw string
	}{
		{"null", "null", true, ""},
		{"string", `"hello"`, false, `"hello"`},
		{"number", "42", false, "42"},
		{"bool", "true", false, "true"},
		{"object", `{"key":"val"}`, false, `{"key":"val"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fv FieldValue
			err := fv.UnmarshalJSON([]byte(tt.input))
			require.NoError(t, err)
			if tt.wantNil {
				assert.Nil(t, fv.Raw)
			} else {
				assert.Equal(t, tt.wantRaw, string(fv.Raw))
			}
		})
	}
}

func TestFieldValue_ToInterface(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
		want any
	}{
		{"nil returns nil", nil, nil},
		{"string", []byte(`"hello"`), "hello"},
		{"float64", []byte(`42`), float64(42)},
		{"bool", []byte(`true`), true},
		{"invalid json returns string", []byte(`not-json`), "not-json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fv := FieldValue{Raw: tt.raw}
			assert.Equal(t, tt.want, fv.ToInterface())
		})
	}
}

func TestFieldValue_RoundTrip(t *testing.T) {
	original := FieldValue{Raw: []byte(`"test-value"`)}
	data, err := json.Marshal(original)
	require.NoError(t, err)

	var restored FieldValue
	err = json.Unmarshal(data, &restored)
	require.NoError(t, err)

	assert.Equal(t, original.Raw, restored.Raw)
}

func TestDecimalKeepsTheNumberAsWritten(t *testing.T) {
	for _, n := range []string{"17.1", "2000", "0", "0.25"} {
		var def QualityDefinition
		require.NoError(t, json.Unmarshal([]byte(`{"quality":"DVD","minSize":`+n+`}`), &def))
		require.NotNil(t, def.MinSize)
		assert.Equal(t, Decimal(n), *def.MinSize)
		out, err := json.Marshal(def)
		require.NoError(t, err)
		assert.JSONEq(t, `{"quality":"DVD","minSize":`+n+`}`, string(out))
	}

	assert.Error(t, json.Unmarshal([]byte(`{"quality":"DVD","minSize":true}`), &QualityDefinition{}))
}

func TestDecimalReadsTheTextItUsedToBeStoredAs(t *testing.T) {
	for _, tc := range []struct{ stored, want, written string }{
		{`"1.5"`, "1.5", `1.5`},
		{`"-1"`, "-1", `-1`},
		{`".5"`, "0.5", `0.5`},
		{`"2."`, "2", `2`},
		{`"+2"`, "2", `2`},
		{`""`, "", `""`},
		{`"large"`, "large", `"large"`},
		{`"Inf"`, "Inf", `"Inf"`},
	} {
		var d Decimal
		require.NoError(t, json.Unmarshal([]byte(tc.stored), &d), "%s would fail the list of every resource of its kind", tc.stored)
		assert.Equal(t, Decimal(tc.want), d, tc.stored)
		out, err := json.Marshal(d)
		require.NoError(t, err, tc.stored)
		assert.Equal(t, tc.written, string(out), tc.stored)
	}
}
