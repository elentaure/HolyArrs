package downloads

import "testing"

func TestStatusReadsTheExternalAddresses(t *testing.T) {
	st := qbitStatus([]byte(`{"last_external_address_v4":"198.51.100.7","last_external_address_v6":"not one"}`), nil)
	if st.ExternalIPs != [2]string{"198.51.100.7", ""} {
		t.Fatalf("%q", st.ExternalIPs)
	}
}
