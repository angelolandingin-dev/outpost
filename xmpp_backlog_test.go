package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestRequestBacklogSyncOfflineModeOmitsMCNT(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()
	c := &XMPPClient{conn: clientConn, myJID: "87@a/om", saveLogOnServer: false}

	ch := make(chan string, 1)
	go func() {
		buf := make([]byte, 4096)
		_ = serverConn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := serverConn.Read(buf)
		if err == nil {
			ch <- string(buf[:n])
		}
	}()
	if err := c.RequestBacklogSync("lastid", "2026-12-17 10:00:00", 3); err != nil {
		t.Fatal(err)
	}
	stanza := <-ch
	for _, want := range []string{"mt='15'", "synclog='1'", "offline='1'"} {
		if !strings.Contains(stanza, want) {
			t.Fatalf("offline request missing %q: %s", want, stanza)
		}
	}
	for _, unwanted := range []string{"mcnt=", "mday=", "mid=", "tdt=", "os="} {
		if strings.Contains(stanza, unwanted) {
			t.Fatalf("offline request must not contain %q: %s", unwanted, stanza)
		}
	}
}

func TestRequestBacklogSyncServerLogMode(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()
	c := &XMPPClient{conn: clientConn, myJID: "87@a/om", saveLogOnServer: true}

	ch := make(chan string, 1)
	go func() {
		buf := make([]byte, 4096)
		_ = serverConn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := serverConn.Read(buf)
		if err == nil {
			ch <- string(buf[:n])
		}
	}()
	if err := c.RequestBacklogSync("lastid", "2026-12-17 10:00:00", 3); err != nil {
		t.Fatal(err)
	}
	stanza := <-ch
	for _, want := range []string{"mt='15'", "synclog='1'", "mid='lastid'", "tdt='2026-12-17 10:00:00'", "os='win'"} {
		if !strings.Contains(stanza, want) {
			t.Fatalf("log request missing %q: %s", want, stanza)
		}
	}
	for _, unwanted := range []string{"mcnt=", "offline="} {
		if strings.Contains(stanza, unwanted) {
			t.Fatalf("log request must not contain %q: %s", unwanted, stanza)
		}
	}
}
