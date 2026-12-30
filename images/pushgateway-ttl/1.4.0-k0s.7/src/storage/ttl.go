// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: 2026 k0s authors

package storage

import "time"

// RunExpiry deletes metric families once they have not been updated for ttl. It
// blocks forever, unless ttl is zero or less, which disables expiry.
func (dms *DiskMetricStore) RunExpiry(ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	for {
		time.Sleep(time.Until(dms.deleteExpired(ttl)))
	}
}

// deleteExpired removes every metric family within each group that has not been
// updated for ttl, including the push timestamp metrics added by the Pushgateway
// itself, and every group left empty by that.
//
// It returns the time at which the next metric family expires, or the current
// time plus ttl if none are left.
func (dms *DiskMetricStore) deleteExpired(ttl time.Duration) time.Time {
	dms.lock.Lock()
	defer dms.lock.Unlock()

	now := time.Now()
	next := now.Add(ttl)
	for key, group := range dms.metricGroups {
		for name, tmf := range group.Metrics {
			expiry := tmf.Timestamp.Add(ttl)
			if expiry.Before(now) {
				delete(group.Metrics, name)
			} else if expiry.Before(next) {
				// Not expired yet. Keep track of the earliest upcoming expiry.
				next = expiry
			}
		}
		if len(group.Metrics) == 0 {
			delete(dms.metricGroups, key)
		}
	}
	return next
}
