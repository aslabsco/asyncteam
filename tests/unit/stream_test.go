package unit

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/asyncteam/asyncteam/internal/stream"
)

func TestHubSubscribeUnsubscribe(t *testing.T) {
	hub := stream.NewHub()
	ch := hub.Subscribe(1)
	assert.NotNil(t, ch)

	hub.Unsubscribe(1, ch)
	// After unsubscribe, channel should be closed
	select {
	case _, ok := <-ch:
		assert.False(t, ok)
	case <-time.After(time.Second):
		t.Fatal("channel not closed")
	}
}

func TestHubBroadcast(t *testing.T) {
	hub := stream.NewHub()
	ch := hub.Subscribe(1)
	defer hub.Unsubscribe(1, ch)

	evt := stream.Event{Name: "chunk", Data: []byte("hello")}
	hub.Broadcast(1, evt)

	select {
	case received := <-ch:
		assert.Equal(t, "chunk", received.Name)
		assert.Equal(t, "hello", string(received.Data))
	case <-time.After(time.Second):
		t.Fatal("did not receive event")
	}
}

func TestHubBroadcastNoSubscribers(t *testing.T) {
	hub := stream.NewHub()
	// Should not panic
	hub.Broadcast(99, stream.Event{Name: "chunk", Data: []byte("hello")})
}

func TestHubMultipleSubscribers(t *testing.T) {
	hub := stream.NewHub()
	ch1 := hub.Subscribe(2)
	ch2 := hub.Subscribe(2)
	defer hub.Unsubscribe(2, ch1)
	defer hub.Unsubscribe(2, ch2)

	hub.Broadcast(2, stream.Event{Name: "status", Data: []byte("running")})

	select {
	case evt := <-ch1:
		assert.Equal(t, "running", string(evt.Data))
	case <-time.After(time.Second):
		t.Fatal("ch1 did not receive")
	}

	select {
	case evt := <-ch2:
		assert.Equal(t, "running", string(evt.Data))
	case <-time.After(time.Second):
		t.Fatal("ch2 did not receive")
	}
}

func TestHubBroadcastMany(t *testing.T) {
	hub := stream.NewHub()
	ch := hub.Subscribe(3)
	defer hub.Unsubscribe(3, ch)

	evts := []stream.Event{
		{Name: "c1", Data: []byte("d1")},
		{Name: "c2", Data: []byte("d2")},
	}
	hub.BroadcastMany(3, evts)

	for _, expected := range evts {
		select {
		case received := <-ch:
			assert.Equal(t, expected.Name, received.Name)
			assert.Equal(t, string(expected.Data), string(received.Data))
		case <-time.After(time.Second):
			t.Fatal("did not receive all events")
		}
	}
}
