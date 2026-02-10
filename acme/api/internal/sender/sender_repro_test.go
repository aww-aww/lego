package sender

import (
	"net/http"
	"testing"
	"github.com/stretchr/testify/assert"
)

func TestNewDoer_TransportWrapping(t *testing.T) {
	client := &http.Client{}

	// First call
	NewDoer(client, "ua1")
	transport1 := client.Transport

	// Second call
	NewDoer(client, "ua2")
	transport2 := client.Transport

	// Verify that transport2 is not wrapping transport1
	// If it is wrapping, it means we are adding layers unnecessarily.

	// Check type
	t1, ok1 := transport1.(*httpsOnly)
	assert.True(t, ok1, "transport1 should be httpsOnly")

	t2, ok2 := transport2.(*httpsOnly)
	assert.True(t, ok2, "transport2 should be httpsOnly")

	// If t2.rt is t1, then we wrapped it again.
	assert.NotEqual(t, t1, t2.rt, "NewDoer should not wrap an already wrapped transport")
}
