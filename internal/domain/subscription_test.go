package domain

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
)

func TestNewSubscription(t *testing.T) {
	now := time.Now()
	cases := []struct {
		caseName    string
		wantErr     bool
		ServiceName string
		Price       int
		UserId      uuid.UUID
		StartDate   time.Time
		EndDate     *time.Time
	}{
		{caseName: "Valid Subscription", wantErr: false, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: now},
		{caseName: "Valid Subscription with EndDate", wantErr: false, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: time.Now(), EndDate: &now},
		{caseName: "Valid no Price", wantErr: false, ServiceName: "TestService", UserId: uuid.New(), StartDate: now},
		{caseName: "Invalid negative Price", wantErr: true, ServiceName: "TestService", Price: -100, UserId: uuid.New(), StartDate: now},
		{caseName: "Invalid no User", wantErr: true, ServiceName: "TestService", Price: 100, StartDate: now},
		{caseName: "Invalid no StartDate", wantErr: true, ServiceName: "TestService", Price: 100, UserId: uuid.New()},
		{caseName: "Invalid no ServiceName", wantErr: true, Price: 100, UserId: uuid.New(), StartDate: now},
		{caseName: "Invalid ServiceName min", wantErr: true, ServiceName: "l", Price: 100, UserId: uuid.New(), StartDate: now},
		{caseName: "Invalid ServiceName max", wantErr: true, ServiceName: strings.Repeat("l", 65), Price: 100, UserId: uuid.New(), StartDate: now},
	}

	for _, c := range cases {
		t.Run(c.caseName, func(t *testing.T) {
			subscription, err := NewSubscription(c.ServiceName, c.Price, c.UserId, c.StartDate, c.EndDate)

			if (c.wantErr) != (err != nil) {
				t.Fatalf("NewSubscription(%s) error %v want error = %t", c.caseName, err, c.wantErr)
			}

			if err != nil {
				return
			}

			want := Subscription{
				ServiceName: c.ServiceName,
				Price:       c.Price,
				UserId:      c.UserId,
				StartDate:   c.StartDate,
				EndDate:     c.EndDate,
			}
			opts := cmp.Options{
				cmpopts.IgnoreFields(Subscription{}, "ID"),
				cmpopts.EquateApproxTime(0),
			}

			if diff := cmp.Diff(want, subscription, opts); diff != "" {
				t.Errorf("NewSubscription() mismatch (-want +got):\n%s", diff)
			}

			if subscription.ID == uuid.Nil {
				t.Error("NewSubscription() did not generate ID")
			}
		})
	}
}
