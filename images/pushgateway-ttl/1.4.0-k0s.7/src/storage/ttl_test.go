// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 k0s authors

package storage

import (
	"testing"
	"time"

	dto "github.com/prometheus/client_model/go"
)

func TestExpiry(t *testing.T) {
	const ttl = 2 * time.Minute
	stale, fresh := time.Now().Add(-3*time.Minute), time.Now().Add(-time.Minute)

	newStore := func(t *testing.T) *DiskMetricStore {
		dms := NewDiskMetricStore("", time.Minute, nil, logger)
		push := func(instance string, pushed time.Time, names ...string) {
			mfs := map[string]*dto.MetricFamily{}
			for _, name := range names {
				name, value := name, 1.0
				mfs[name] = &dto.MetricFamily{
					Name:   &name,
					Type:   dto.MetricType_GAUGE.Enum(),
					Metric: []*dto.Metric{{Gauge: &dto.Gauge{Value: &value}}},
				}
			}
			done := make(chan error, 1)
			dms.SubmitWriteRequest(WriteRequest{
				Labels:         map[string]string{"job": "etcd", "instance": instance},
				Timestamp:      pushed,
				MetricFamilies: mfs,
				Done:           done,
			})
			for err := range done {
				t.Fatal(err)
			}
		}
		push("stopped", stale, "a")
		push("running", stale, "a", "b")
		push("running", fresh, "a")
		return dms
	}
	stored := func(dms *DiskMetricStore, instance, name string) bool {
		key := groupingKeyFor(map[string]string{"job": "etcd", "instance": instance})
		_, ok := dms.GetMetricFamiliesMap()[key].Metrics[name]
		return ok
	}

	t.Run("deletes only what is no longer pushed", func(t *testing.T) {
		dms := newStore(t)
		next := dms.deleteExpired(ttl)
		if !stored(dms, "running", "a") {
			t.Error("a is still pushed by running, but was deleted")
		}
		if stored(dms, "running", "b") {
			t.Error("b is no longer pushed by running, but was kept")
		}
		if stored(dms, "stopped", "a") {
			t.Error("a is no longer pushed by stopped, but was kept")
		}
		if n := len(dms.GetMetricFamiliesMap()); n != 1 {
			t.Errorf("got %d groups, want only running", n)
		}
		if want := fresh.Add(ttl); !next.Equal(want) {
			t.Errorf("next expiry at %s, want %s", next, want)
		}
	})

	t.Run("waits for readers", func(t *testing.T) {
		dms := newStore(t)
		done := make(chan struct{})
		dms.lock.RLock()
		go func() {
			dms.deleteExpired(ttl)
			close(done)
		}()
		select {
		case <-done:
			t.Error("deleted while the store was being read")
		case <-time.After(100 * time.Millisecond):
		}
		dms.lock.RUnlock()
		<-done
	})

	t.Run("deletes again at the next expiry", func(t *testing.T) {
		dms := newStore(t)
		go dms.RunExpiry(time.Since(fresh) + 200*time.Millisecond)
		for start := time.Now(); len(dms.GetMetricFamiliesMap()) > 0; time.Sleep(10 * time.Millisecond) {
			if time.Since(start) > 5*time.Second {
				t.Fatal("not everything was deleted")
			}
		}
	})

	for _, ttl := range []time.Duration{0, -time.Minute} {
		t.Run("keeps everything with a TTL of "+ttl.String(), func(t *testing.T) {
			dms := newStore(t)
			dms.RunExpiry(ttl)
			if !stored(dms, "stopped", "a") || !stored(dms, "running", "a") || !stored(dms, "running", "b") {
				t.Error("something was deleted")
			}
		})
	}
}
