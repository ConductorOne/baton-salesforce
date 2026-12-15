package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/conductorone/simpleforce"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const soapFaultTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:sf="urn:fault.partner.soap.sforce.com" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <soapenv:Body>
    <soapenv:Fault>
      <faultcode>%s</faultcode>
      <faultstring>%s</faultstring>
    </soapenv:Fault>
  </soapenv:Body>
</soapenv:Envelope>`

func TestPingLoginPasswordErrorCodes(t *testing.T) {
	tests := []struct {
		name        string
		faultCode   string
		faultString string
		want        codes.Code
	}{
		{"invalid login", "sf:INVALID_LOGIN", "INVALID_LOGIN: Invalid username, password, security token; or user locked out.", codes.Unauthenticated},
		{"security token required", "sf:LOGIN_MUST_USE_SECURITY_TOKEN", "LOGIN_MUST_USE_SECURITY_TOKEN: Invalid username, password, security token; or user locked out.", codes.Unauthenticated},
		{"password expired", "sf:PASSWORD_EXPIRED", "PASSWORD_EXPIRED: The password has expired.", codes.Unauthenticated},
		{"other fault", "sf:UNKNOWN_EXCEPTION", "UNKNOWN_EXCEPTION: something went wrong", codes.Unknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/xml")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = fmt.Fprintf(w, soapFaultTemplate, tt.faultCode, tt.faultString)
			}))
			defer srv.Close()

			c := New(srv.URL, nil, "user@example.com", "bad-password", "bad-token")
			_, err := c.Ping(context.Background())
			require.Error(t, err)
			require.Equal(t, tt.want, status.Code(err))

			if tt.want == codes.Unknown {
				// Non-credential faults are returned unchanged.
				var sfErr simpleforce.SalesforceError
				require.True(t, errors.As(err, &sfErr))
				require.Equal(t, tt.faultCode, sfErr.ErrorCode)
			}
		})
	}
}

func TestLoginPasswordErrorPassesThroughNonSalesforceErrors(t *testing.T) {
	orig := errors.New("dial tcp: connection refused")
	require.Same(t, orig, loginPasswordError(orig))
}
