//go:build !windows

package main

import (
	"encoding/binary"
	"net"
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
)

// Traceroute via unprivileged ICMP datagram sockets (SOCK_DGRAM/IPPROTO_ICMP).
// macOS allows these for every user; on Linux they need net.ipv4.ping_group_range
// to include the user's group. All TTL probes are sent at once over one socket
// and replies are matched back by ICMP sequence number, mirroring the parallel
// IcmpSendEcho approach used on Windows.

var (
	icmpSeq       atomic.Uint32
	traceSem      = make(chan struct{}, 64)
	tracePayload  = []byte("clash-bench-ping-probe-01234567")
	traceDeadline = 1200 * time.Millisecond
)

func runTracert(ip string) []Hop {
	dst := net.ParseIP(ip).To4()
	if dst == nil {
		return nil
	}
	traceSem <- struct{}{}
	defer func() { <-traceSem }()

	conn, err := icmp.ListenPacket("udp4", "0.0.0.0")
	if err != nil {
		return nil
	}
	defer conn.Close()
	pc := conn.IPv4PacketConn()

	id := os.Getpid() & 0xffff
	seqTTL := make(map[uint16]int, traceMaxHops)
	sentAt := make([]time.Time, traceMaxHops+1)
	dstAddr := &net.UDPAddr{IP: dst}
	for ttl := 1; ttl <= traceMaxHops; ttl++ {
		seq := uint16(icmpSeq.Add(1))
		msg := icmp.Message{
			Type: ipv4.ICMPTypeEcho,
			Body: &icmp.Echo{ID: id, Seq: int(seq), Data: tracePayload},
		}
		b, err := msg.Marshal(nil)
		if err != nil {
			return nil
		}
		if err := pc.SetTTL(ttl); err != nil {
			return nil
		}
		sentAt[ttl] = time.Now()
		if _, err := conn.WriteTo(b, dstAddr); err != nil {
			continue
		}
		seqTTL[seq] = ttl
	}

	raw := make([]hopRes, traceMaxHops)
	for i := range raw {
		raw[i].ip = "*"
	}
	answered := 0
	reachedTTL := traceMaxHops + 1
	_ = conn.SetReadDeadline(time.Now().Add(traceDeadline))
	buf := make([]byte, 1500)
	for {
		n, peer, err := conn.ReadFrom(buf)
		if err != nil {
			break // deadline or socket error
		}
		now := time.Now()
		msg, err := icmp.ParseMessage(1, buf[:n])
		if err != nil {
			continue
		}
		var seq uint16
		reached := false
		switch msg.Type {
		case ipv4.ICMPTypeEchoReply:
			echo, ok := msg.Body.(*icmp.Echo)
			if !ok || !addrIP(peer).Equal(dst) {
				continue
			}
			seq, reached = uint16(echo.Seq), true
		case ipv4.ICMPTypeTimeExceeded:
			te, ok := msg.Body.(*icmp.TimeExceeded)
			if !ok {
				continue
			}
			s, ok := quotedEchoSeq(te.Data, dst)
			if !ok {
				continue
			}
			seq = s
		default:
			continue
		}
		ttl, ok := seqTTL[seq]
		if !ok || raw[ttl-1].ip != "*" {
			continue
		}
		ms := int(now.Sub(sentAt[ttl]) / time.Millisecond)
		if ms == 0 {
			ms = 1
		}
		hopIP := addrIP(peer).String()
		raw[ttl-1] = hopRes{ip: hopIP, ms: &ms, reached: reached || hopIP == dst.String()}
		answered++
		if raw[ttl-1].reached && ttl < reachedTTL {
			reachedTTL = ttl
		}
		if answered >= traceMaxHops || allAnsweredBelow(raw, reachedTTL) {
			break
		}
	}
	return finalizeHops(raw)
}

// allAnsweredBelow reports whether the destination was reached and every hop
// before it has already replied, so waiting longer cannot add information.
func allAnsweredBelow(raw []hopRes, reachedTTL int) bool {
	if reachedTTL > len(raw) {
		return false
	}
	for i := 0; i < reachedTTL-1; i++ {
		if raw[i].ip == "*" {
			return false
		}
	}
	return true
}

// quotedEchoSeq extracts the ICMP echo sequence number from the original
// datagram quoted inside an ICMP error, checking it was ours to dst.
func quotedEchoSeq(data []byte, dst net.IP) (uint16, bool) {
	if len(data) < 20 || data[0]>>4 != 4 {
		return 0, false
	}
	ihl := int(data[0]&0x0f) * 4
	if ihl < 20 || len(data) < ihl+8 {
		return 0, false
	}
	if !net.IP(data[16:20]).Equal(dst) || data[9] != 1 || data[ihl] != 8 {
		return 0, false
	}
	// The kernel may rewrite the echo ID (Linux uses the socket port), so
	// match on sequence number only; sequence numbers are process-unique.
	return binary.BigEndian.Uint16(data[ihl+6 : ihl+8]), true
}

func addrIP(a net.Addr) net.IP {
	switch v := a.(type) {
	case *net.UDPAddr:
		return v.IP
	case *net.IPAddr:
		return v.IP
	}
	return nil
}
