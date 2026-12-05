package memstore

import (
	"testing"

	"traceboard/internal/store"
	"traceboard/internal/store/storetest"
)

func TestConformance(t *testing.T) {
	storetest.Run(t, func(*testing.T) store.Store { return New() })
}
