package devices

import (
	"net/netip"
	"reflect"
	"testing"

	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
	"tailscale.com/types/key"
	"tailscale.com/types/views"
)

func TestFromStatus(t *testing.T) {
	const me, someoneElse tailcfg.UserID = 1, 2
	tags := views.SliceOf([]string{"tag:server"})

	peer := func(id, dnsName, os string, user tailcfg.UserID, online bool) *ipnstate.PeerStatus {
		return &ipnstate.PeerStatus{
			ID:       tailcfg.StableNodeID(id),
			HostName: "host-" + id,
			DNSName:  dnsName,
			OS:       os,
			UserID:   user,
			Online:   online,
			TailscaleIPs: []netip.Addr{
				netip.MustParseAddr("fd7a:115c:a1e0::1"),
				netip.MustParseAddr("100.64.0." + id),
			},
		}
	}
	tagged := peer("6", "server.tail.ts.net.", "linux", me, true)
	tagged.Tags = &tags

	st := &ipnstate.Status{
		Self: &ipnstate.PeerStatus{UserID: me},
		User: map[tailcfg.UserID]tailcfg.UserProfile{me: {DisplayName: "Artur"}},
		Peer: map[key.NodePublic]*ipnstate.PeerStatus{
			key.NewNode().Public(): peer("1", "dcos-nagi.tail.ts.net.", "linux", me, true),
			key.NewNode().Public(): peer("2", "A54.tail.ts.net.", "android", me, true),
			key.NewNode().Public(): peer("3", "omarchy.tail.ts.net.", "linux", me, false),
			key.NewNode().Public(): peer("4", "", "windows", me, true),
			key.NewNode().Public(): peer("5", "friend.tail.ts.net.", "macOS", someoneElse, true),
			key.NewNode().Public(): tagged,
		},
	}
	targets := []apitype.FileTarget{
		{Node: &tailcfg.Node{StableID: "1"}},
		{Node: &tailcfg.Node{StableID: "2"}},
		{Node: &tailcfg.Node{StableID: "3"}},
	}

	want := List{
		Owner: "Artur",
		Devices: []Device{
			{ID: "2", Name: "A54", IP: "100.64.0.2", OS: "android", Online: true, CanReceive: true},
			{ID: "1", Name: "dcos-nagi", IP: "100.64.0.1", OS: "linux", Online: true, CanReceive: true},
			{ID: "4", Name: "host-4", IP: "100.64.0.4", OS: "windows", Online: true, CanReceive: false},
			{ID: "3", Name: "omarchy", IP: "100.64.0.3", OS: "linux", Online: false, CanReceive: false},
		},
	}
	if got := fromStatus(st, targets); !reflect.DeepEqual(got, want) {
		t.Errorf("fromStatus() =\n%+v\nwant\n%+v", got, want)
	}
}
