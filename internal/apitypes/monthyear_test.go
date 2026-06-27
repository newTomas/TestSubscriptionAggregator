package apitypes

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestMonthYearUnmarshal(t *testing.T) {
	cases := []struct {
		caseName string
		wantErr  bool
		data     string
		want     time.Time
	}{
		{caseName: "Valid MonthYear", wantErr: false, data: "\"12-2010\"", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
		{caseName: "Invalid MonthYear date", wantErr: true, data: "\"13-2010\"", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
		{caseName: "Invalid MonthYear format", wantErr: true, data: "\"2026-05-05\"", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			var res MonthYear
			err := json.Unmarshal([]byte(c.data), &res)
			if (c.wantErr) != (err != nil) {
				t.Fatalf("MonthYear.Unmarshal(%s) error %v want error = %t", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if diff := cmp.Diff(c.want, res.Time()); diff != "" {
				t.Errorf("MonthYear.Unmarshal() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
func TestMonthYearMarshal(t *testing.T) {
	cases := []struct {
		caseName string
		data     MonthYear
		want     string
	}{
		{caseName: "Valid MonthYear", data: MonthYear(time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)), want: "\"12-2010\""},
		{caseName: "Valid MonthYear with time", data: MonthYear(time.Date(2010, 12, 15, 12, 11, 10, 9, time.UTC)), want: "\"12-2010\""},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			data, err := json.Marshal(c.data)

			if err != nil {
				t.Fatalf("MonthYear.Marshal(%s) error %v", c.caseName, err)
			}

			if diff := cmp.Diff(c.want, string(data)); diff != "" {
				t.Errorf("MonthYear.Marshal() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestMonthParse(t *testing.T) {
	cases := []struct {
		caseName string
		wantErr  bool
		data     string
		want     time.Time
	}{
		{caseName: "Valid MonthYear", wantErr: false, data: "12-2010", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
		{caseName: "Invalid MonthYear date", wantErr: true, data: "13-2010", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
		{caseName: "Invalid MonthYear format", wantErr: true, data: "2026-05-05", want: time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			res, err := ParseMonthYear(c.data)
			if (c.wantErr) != (err != nil) {
				t.Fatalf("MonthYear.Parse(%s) error %v want error = %t", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			if diff := cmp.Diff(c.want, res.Time()); diff != "" {
				t.Errorf("MonthYear.Parse() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
func TestMonthStringify(t *testing.T) {
	cases := []struct {
		caseName string
		data     MonthYear
		want     string
	}{
		{caseName: "Valid MonthYear", data: MonthYear(time.Date(2010, 12, 1, 0, 0, 0, 0, time.UTC)), want: "12-2010"},
		{caseName: "Valid MonthYear with time", data: MonthYear(time.Date(2010, 12, 15, 12, 11, 10, 9, time.UTC)), want: "12-2010"},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			data := c.data.String()

			if diff := cmp.Diff(c.want, string(data)); diff != "" {
				t.Errorf("MonthYear.String() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
