// Package devices lists the user's own devices from the local tailscaled,
// marking which ones can receive files with Taildrop right now.
package devices

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"
	"tailscale.com/ipn/ipnstate"
	"tailscale.com/tailcfg"
)

// Device is one of the user's devices.
type Device struct {
	ID     string `json:"id"`   // stable node ID
	Name   string `json:"name"` // first label of the MagicDNS name, as the Tailscale app shows it
	IP     string `json:"ip"`   // Tailscale IPv4 address
	OS     string `json:"os"`   // "macOS", "linux", "android", "iOS", "windows"…
	Online bool   `json:"online"`
	// CanReceive is true when the device is online and tailscaled lists it as
	// a Taildrop target.
	CanReceive bool `json:"canReceive"`
}

// List is the user's devices, sorted by name, without this machine.
type List struct {
	Owner   string   `json:"owner"` // the user's display name
	Devices []Device `json:"devices"`
}

// Load asks the local tailscaled for the user's devices.
func Load(ctx context.Context, lc *local.Client) (List, error) {
	st, err := lc.Status(ctx)
	if err != nil {
		return List{}, err
	}
	targets, err := lc.FileTargets(ctx)
	if err != nil {
		return List{}, err
	}
	return fromStatus(st, targets), nil
}

// fromStatus keeps the peers owned by the same user as this machine, since
// Taildrop only sends between one user's devices. Tagged devices belong to
// no user and are left out.
func fromStatus(st *ipnstate.Status, targets []apitype.FileTarget) List {
	var list List
	if st.Self == nil {
		return list
	}
	if u, ok := st.User[st.Self.UserID]; ok {
		list.Owner = u.DisplayName
	}

	isTarget := make(map[tailcfg.StableNodeID]bool, len(targets))
	for _, t := range targets {
		if t.Node != nil {
			isTarget[t.Node.StableID] = true
		}
	}

	for _, p := range st.Peer {
		if p.UserID != st.Self.UserID || (p.Tags != nil && p.Tags.Len() > 0) {
			continue
		}
		list.Devices = append(list.Devices, Device{
			ID:         string(p.ID),
			Name:       name(p),
			IP:         ipv4(p),
			OS:         p.OS,
			Online:     p.Online,
			CanReceive: p.Online && isTarget[p.ID],
		})
	}
	slices.SortFunc(list.Devices, func(a, b Device) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return list
}

// SelfName returns this machine's name as the other devices list it.
func SelfName(ctx context.Context, lc *local.Client) (string, error) {
	st, err := lc.StatusWithoutPeers(ctx)
	if err != nil {
		return "", err
	}
	if st.Self == nil {
		return "", nil
	}
	return name(st.Self), nil
}

func name(p *ipnstate.PeerStatus) string {
	if label, _, _ := strings.Cut(p.DNSName, "."); label != "" {
		return label
	}
	return p.HostName
}

func ipv4(p *ipnstate.PeerStatus) string {
	for _, ip := range p.TailscaleIPs {
		if ip.Is4() {
			return ip.String()
		}
	}
	return ""
}
