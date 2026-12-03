// Copyright 2018-present the CoreDHCP Authors. All rights reserved
// This source code is licensed under the MIT license found in the
// LICENSE file in the root directory of this source tree.

package server

import (
	"net"
	"testing"

	"github.com/coredhcp/coredhcp/handler"
	"github.com/insomniacslk/dhcp/dhcpv4"
)

func TestHandleMsg4Decline(t *testing.T) {
	for _, tc := range []struct {
		name    string
		consume bool
	}{
		{name: "lease plugin consumes decline", consume: true},
		{name: "option plugin passes response through"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			// A nil connection deliberately catches any attempted response:
			// DHCPDECLINE is processed for bookkeeping only, never answered.
			listener := &listener4{handlers: []handler.Handler4{
				func(req, resp *dhcpv4.DHCPv4) (*dhcpv4.DHCPv4, bool) {
					called = true
					if req.MessageType() != dhcpv4.MessageTypeDecline {
						t.Fatalf("message type: %s", req.MessageType())
					}
					if resp == nil {
						t.Fatal("option plugins require the normal response template")
					}
					resp.UpdateOption(dhcpv4.OptServerIdentifier(net.IPv4(192, 0, 2, 1)))
					if tc.consume {
						return nil, true
					}
					return resp, false
				},
			}}
			request, err := dhcpv4.New(
				dhcpv4.WithMessageType(dhcpv4.MessageTypeDecline),
				dhcpv4.WithHwAddr(net.HardwareAddr{0x02, 0, 0, 0, 0, 1}),
				dhcpv4.WithOption(dhcpv4.OptRequestedIPAddress(net.IPv4(192, 0, 2, 10))),
			)
			if err != nil {
				t.Fatal(err)
			}
			listener.HandleMsg4(request.ToBytes(), nil, &net.UDPAddr{Port: dhcpv4.ClientPort})
			if !called {
				t.Fatal("DHCPDECLINE was dropped before reaching the plugin chain")
			}
		})
	}
}

func TestHandleMsg4DeclineWithoutPlugins(t *testing.T) {
	request, err := dhcpv4.New(dhcpv4.WithMessageType(dhcpv4.MessageTypeDecline))
	if err != nil {
		t.Fatal(err)
	}
	// No listener socket is needed because DECLINE must never be answered.
	(&listener4{}).HandleMsg4(request.ToBytes(), nil, &net.UDPAddr{Port: dhcpv4.ClientPort})
}
