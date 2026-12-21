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

func TestRequestOfflineMessagesAndChatroomBacklogSync(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()
	c := &XMPPClient{conn: clientConn, myJID: "87@a/om", saveLogOnServer: true}

	readOne := func() string {
		buf := make([]byte, 4096)
		_ = serverConn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := serverConn.Read(buf)
		if err != nil {
			t.Fatalf("read stanza: %v", err)
		}
		return string(buf[:n])
	}

	done := make(chan string, 3)
	go func() {
		done <- readOne()
		done <- readOne()
		done <- readOne()
	}()

	if err := c.RequestOfflineMessages(); err != nil {
		t.Fatal(err)
	}
	if err := c.RequestBacklogSyncWithAMID("dm2", "dm2,dm1", "2026-12-20 10:00:00", 3); err != nil {
		t.Fatal(err)
	}
	if err := c.RequestChatroomBacklogSync("room1@conference.a|r2|r2,r1|2026-12-20 09:00:00", 4); err != nil {
		t.Fatal(err)
	}

	s1 := <-done
	for _, want := range []string{"type='custom'", "mt='5'", "cmd='52'", "from='87@a/om'"} {
		if !strings.Contains(s1, want) {
			t.Fatalf("RequestOfflineMessages missing %q: %s", want, s1)
		}
	}

	s2 := <-done
	for _, want := range []string{"mt='15'", "synclog='1'", "mid='dm2'", "amid='dm2,dm1'", "tdt='2026-12-20 10:00:00'", "os='win'"} {
		if !strings.Contains(s2, want) {
			t.Fatalf("RequestBacklogSyncWithAMID missing %q: %s", want, s2)
		}
	}
	for _, unwanted := range []string{"mcnt=", "offline="} {
		if strings.Contains(s2, unwanted) {
			t.Fatalf("RequestBacklogSyncWithAMID must not contain %q: %s", unwanted, s2)
		}
	}

	s3 := <-done
	for _, want := range []string{"mt='15'", "chatroom='1'", "synclog='1'", "mid='room1@conference.a|r2|r2,r1|2026-12-20 09:00:00'", "rsid='4'"} {
		if !strings.Contains(s3, want) {
			t.Fatalf("RequestChatroomBacklogSync missing %q: %s", want, s3)
		}
	}
	if strings.Contains(s3, "mcnt=") {
		t.Fatalf("RequestChatroomBacklogSync must not contain mcnt=: %s", s3)
	}
}

func TestSyncBacklogUsesNonRoomCursorAndSyncsActiveRooms(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	c := &XMPPClient{conn: clientConn, myJID: "87@a/om", saveLogOnServer: true}
	a := &App{
		xmpp:   c,
		status: StatusInfo{Connected: true},
		config: AppConfig{LeftRooms: []string{"left@conference.a"}},
		meta: &MetadataCache{
			Chatrooms: []Chatroom{
				{Key: "active@conference.a", Name: "Active"},
				{Key: "left@conference.a", Name: "Left"},
			},
		},
		messages: []Message{
			{MessageID: "dm-1", Date: "2026-12-20", Time: "08:00:00", IsChatroom: false},
			{MessageID: "dm-2", Date: "2026-12-20", Time: "09:00:00", IsChatroom: false},
			{MessageID: "room-9", Date: "2026-12-20", Time: "10:00:00", IsChatroom: true, GroupChatKey: "active@conference.a"},
		},
	}

	collected := make(chan string, 1)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 8192)
		for {
			_ = serverConn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			n, err := serverConn.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		collected <- sb.String()
	}()

	if err := a.SyncBacklog(3); err != nil {
		t.Fatal(err)
	}
	wire := <-collected

	if !strings.Contains(wire, "cmd='52'") {
		t.Fatalf("SyncBacklog did not trigger cmd='52' offline flush: %s", wire)
	}
	if !strings.Contains(wire, "mid='dm-2' amid='dm-2,dm-1'") {
		t.Fatalf("SyncBacklog personal DM cursor poisoned by room message: %s", wire)
	}
	if !strings.Contains(wire, "chatroom='1' synclog='1' mid='active@conference.a|room-9|room-9|") {
		t.Fatalf("SyncBacklog did not request active room backlog: %s", wire)
	}
	if strings.Contains(wire, "left@conference.a") {
		t.Fatalf("SyncBacklog requested left room: %s", wire)
	}
}

func TestHandleMessageOfflineAndSyncLogAttributes(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()

	var got []Message
	c := &XMPPClient{
		conn:     clientConn,
		myJID:    "87@a/om",
		selfName: "Me",
		cb: XMPPCallbacks{
			OnMessage: func(m Message) { got = append(got, m) },
		},
	}

	// Drain any unexpected outgoing receipts.
	receiptCh := make(chan string, 1)
	go func() {
		buf := make([]byte, 1024)
		_ = serverConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		n, _ := serverConn.Read(buf)
		receiptCh <- string(buf[:n])
	}()

	// 1. Offline DM with offmsg='1', synclog='1', dname, fi='1'.
	c.handleMessage(rawMessage{
		ID:      "off-dm-1",
		From:    "12@a",
		To:      "87@a",
		Type:    "chat",
		OffMsg:  "1",
		SyncLog: "1",
		DName:   "Alice",
		FI:      "1",
		DT:      time.Now().UTC().Format("2006-01-02 15:04:05"),
		Body:    "report.pdf",
	})
	// 2. Offline room message with offmsg='1', gckey.
	c.handleMessage(rawMessage{
		ID:      "off-room-1",
		From:    "12@a",
		To:      "87@a",
		Type:    "groupchat",
		OffMsg:  "1",
		SyncLog: "1",
		GCKey:   "eng@conference.a",
		FU:      "12",
		Body:    "missed room msg",
	})
	// 3. Historical already-read backlog row (cmd='11', synclog='1', no offmsg).
	c.handleMessage(rawMessage{
		ID:      "hist-dm-1",
		From:    "12@a",
		To:      "87@a",
		Type:    "chat",
		Cmd:     "11",
		SyncLog: "1",
		Body:    "old read msg",
	})

	if len(got) != 3 {
		t.Fatalf("got %d messages, want 3", len(got))
	}
	if !got[0].IsUnread || !got[0].IsFile || got[0].From != "Alice" {
		t.Fatalf("offline DM parsed wrong: %+v", got[0])
	}
	if !got[1].IsChatroom || got[1].GroupChatKey != "eng@conference.a" || !got[1].IsUnread {
		t.Fatalf("offline room msg parsed wrong: %+v", got[1])
	}
	if got[2].IsUnread {
		t.Fatalf("historical cmd='11' backlog marked unread: %+v", got[2])
	}
	if receipt := <-receiptCh; receipt != "" {
		t.Fatalf("synced/offline messages should not emit live delivered receipt: %s", receipt)
	}
}

func TestChronoInsertAndOutOfOrderCursorSelection(t *testing.T) {
	var msgs []Message
	msgs = insertMessageChronoLocked(msgs, Message{MessageID: "dec19-a", Date: "2026-12-19", Time: "16:54:29", IsChatroom: true, GroupChatKey: "r@conference.a"})
	msgs = insertMessageChronoLocked(msgs, Message{MessageID: "dec21-a", Date: "2026-12-21", Time: "07:53:44", IsChatroom: true, GroupChatKey: "r@conference.a"})
	msgs = insertMessageChronoLocked(msgs, Message{MessageID: "dec21-b", Date: "2026-12-21", Time: "08:01:11", IsChatroom: true, GroupChatKey: "r@conference.a"})
	// Older message arriving after newer messages must be inserted in chronological order.
	msgs = insertMessageChronoLocked(msgs, Message{MessageID: "dec19-b", Date: "2026-12-19", Time: "16:55:44", IsChatroom: true, GroupChatKey: "r@conference.a"})

	wantOrder := []string{"dec19-a", "dec19-b", "dec21-a", "dec21-b"}
	for i, want := range wantOrder {
		if msgs[i].MessageID != want {
			t.Fatalf("msgs[%d].MessageID = %q, want %q", i, msgs[i].MessageID, want)
		}
	}

	// Even if a.messages contains pre-existing out-of-order DB rows, SyncBacklog picks the chronologically newest cursor.
	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	defer serverConn.Close()
	c := &XMPPClient{conn: clientConn, myJID: "87@a/om", saveLogOnServer: true}
	a := &App{
		xmpp:   c,
		status: StatusInfo{Connected: true},
		meta: &MetadataCache{
			Chatrooms: []Chatroom{{Key: "r@conference.a", Name: "Room"}},
		},
		messages: []Message{
			{MessageID: "dm-new", Date: "2026-12-21", Time: "08:05:00", IsChatroom: false},
			{MessageID: "dm-old", Date: "2026-12-19", Time: "12:00:00", IsChatroom: false},
			{MessageID: "room-new", Date: "2026-12-21", Time: "08:01:11", IsChatroom: true, GroupChatKey: "r@conference.a"},
			{MessageID: "room-old", Date: "2026-12-19", Time: "16:55:44", IsChatroom: true, GroupChatKey: "r@conference.a"},
		},
	}

	collected := make(chan string, 1)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 8192)
		for {
			_ = serverConn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
			n, err := serverConn.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		collected <- sb.String()
	}()
	if err := a.SyncBacklog(3); err != nil {
		t.Fatal(err)
	}
	wire := <-collected
	if !strings.Contains(wire, "mid='dm-new' amid='dm-new,dm-old'") {
		t.Fatalf("DM cursor did not pick chronologically newest message: %s", wire)
	}
	if !strings.Contains(wire, "mid='r@conference.a|room-new|room-new,room-old|") {
		t.Fatalf("Room cursor did not pick chronologically newest message: %s", wire)
	}
}
