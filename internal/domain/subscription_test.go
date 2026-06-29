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
	later := now.Add(time.Hour)
	cases := []struct {
		caseName    string
		wantErr     bool
		ServiceName string
		Price       int
		UserId      uuid.UUID
		StartDate   time.Time
		EndDate     *time.Time
	}{
		{caseName: "Valid Subscription", wantErr: false, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Valid Subscription with EndDate", wantErr: false, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: now, EndDate: &later},
		{caseName: "Valid short ServiceName", wantErr: false, ServiceName: "TV", Price: 100, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Valid zero Price", wantErr: false, ServiceName: "TestService", Price: 0, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Invalid negative Price", wantErr: true, ServiceName: "TestService", Price: -100, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Invalid huge Price", wantErr: true, ServiceName: "TestService", Price: 2147483648, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Invalid no User", wantErr: true, ServiceName: "TestService", Price: 100, UserId: uuid.Nil, StartDate: now, EndDate: nil},
		{caseName: "Invalid no StartDate", wantErr: true, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: time.Time{}, EndDate: nil},
		{caseName: "Invalid no ServiceName", wantErr: true, ServiceName: "", Price: 100, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Invalid ServiceName max", wantErr: true, ServiceName: strings.Repeat("l", 65), Price: 100, UserId: uuid.New(), StartDate: now, EndDate: nil},
		{caseName: "Invalid EndDate before StartDate", wantErr: true, ServiceName: "TestService", Price: 100, UserId: uuid.New(), StartDate: later, EndDate: &now},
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
				ID:          uuid.Nil,
				ServiceName: c.ServiceName,
				Price:       c.Price,
				UserId:      c.UserId,
				StartDate:   c.StartDate,
				EndDate:     c.EndDate,
			}
			var emptySub Subscription
			opts := cmp.Options{
				cmpopts.IgnoreFields(emptySub, "ID"),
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
