package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/adminsyspro/terraform-provider-proxcenter/internal/vmconfig"
)

// ProxCenter writes tag=1, the native VLAN, on a vDC NIC sent without a VLAN.
func TestNativeVLANReadsAsUnset(t *testing.T) {
	one, tagged := int64(1), int64(150)
	cases := []struct {
		name      string
		have      *int64
		prior     types.Int64
		importing bool
		want      types.Int64
	}{
		{"not described", &one, types.Int64Null(), false, types.Int64Null()},
		{"described as 1", &one, types.Int64Value(1), false, types.Int64Value(1)},
		{"another VLAN is a drift", &tagged, types.Int64Null(), false, types.Int64Value(150)},
		{"imported", &one, types.Int64Null(), true, types.Int64Value(1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			slot := types.StringValue("net0")
			vm := readNICs([]vmconfig.NIC{{Slot: "net0", Bridge: "vmbr0", VLAN: c.have}}, []networkModel{{Slot: slot, VLAN: c.prior}}, c.importing)
			if !vm[0].VLAN.Equal(c.want) {
				t.Errorf("VM: got %s, want %s", vm[0].VLAN, c.want)
			}
			ct := readCTNICs([]vmconfig.CTNIC{{Slot: "net0", Bridge: "vmbr0", VLAN: c.have}}, []ctNetworkModel{{Slot: slot, VLAN: c.prior}}, c.importing)
			if !ct[0].VLAN.Equal(c.want) {
				t.Errorf("CT: got %s, want %s", ct[0].VLAN, c.want)
			}
		})
	}
}
