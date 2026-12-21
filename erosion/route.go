// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"container/heap"
	"math"
)

// Routing is the water routing over a mesh at one elevation.
type Routing struct {
	// Filled is the elevation with depressions filled, in km.
	Filled []float64

	// Receiver is the sample each sample drains to, or -1 for a base-level
	// sample. Following Receiver always ends at a base-level sample.
	Receiver []int32

	// Length is the distance in km from each sample to its receiver. It is 0
	// at base level.
	Length []float64

	// Order lists the samples from headwaters to outlets: every sample
	// appears after all the samples that drain into it.
	Order []int32

	// Area is the upstream area in km², including the sample's own.
	Area []float64
}

type item struct {
	z float64
	i int32
}

type queue []item

func (q queue) Len() int { return len(q) }

func (q queue) Less(a, b int) bool {
	if q[a].z != q[b].z {
		return q[a].z < q[b].z
	}
	return q[a].i < q[b].i
}

func (q queue) Swap(a, b int) { q[a], q[b] = q[b], q[a] }

func (q *queue) Push(x any) { *q = append(*q, x.(item)) }

func (q *queue) Pop() any {
	old := *q
	n := len(old)
	it := old[n-1]
	*q = old[:n-1]
	return it
}

// Route builds the drainage tree of z over the mesh. Samples with sea true are
// outlets. If no sample is an outlet, the lowest sample is.
//
// Depressions are resolved by a priority flood: every sample is visited from
// the lowest outlet upward, so a sample inside a pit is given a receiver on
// the pit's rim and Filled is at least as high as that rim.
func Route(m *Mesh, z []float64, sea []bool) *Routing {
	n := m.Samples()
	r := &Routing{
		Filled:   append([]float64(nil), z...),
		Receiver: make([]int32, n),
		Length:   make([]float64, n),
		Area:     append([]float64(nil), m.Area...),
	}
	for i := range r.Receiver {
		r.Receiver[i] = -1
	}

	visited := make([]bool, n)
	q := make(queue, 0, n)
	for i := 0; i < n; i++ {
		if sea[i] {
			visited[i] = true
			q = append(q, item{z[i], int32(i)})
		}
	}
	if len(q) == 0 {
		lowest := 0
		for i := 1; i < n; i++ {
			if z[i] < z[lowest] || (z[i] == z[lowest] && i < lowest) {
				lowest = i
			}
		}
		visited[lowest] = true
		q = append(q, item{z[lowest], int32(lowest)})
	}
	heap.Init(&q)
	for q.Len() > 0 {
		it := heap.Pop(&q).(item)
		v := it.i
		for k := m.Offsets[v]; k < m.Offsets[v+1]; k++ {
			u := m.Neighbours[k]
			if visited[u] {
				continue
			}
			visited[u] = true
			r.Receiver[u] = v
			r.Length[u] = m.Lengths[k]
			r.Filled[u] = math.Max(z[u], it.z)
			heap.Push(&q, item{r.Filled[u], u})
		}
	}

	// Every sample drains to an outlet, so a donor count of zero finds the
	// headwaters, and following receivers gives a topological order.
	donors := make([]int32, n)
	for _, receiver := range r.Receiver {
		if receiver >= 0 {
			donors[receiver]++
		}
	}
	r.Order = make([]int32, 0, n)
	ready := make([]int32, 0, n)
	for i := 0; i < n; i++ {
		if donors[i] == 0 {
			ready = append(ready, int32(i))
		}
	}
	for head := 0; head < len(ready); head++ {
		u := ready[head]
		r.Order = append(r.Order, u)
		if v := r.Receiver[u]; v >= 0 {
			donors[v]--
			if donors[v] == 0 {
				ready = append(ready, v)
			}
		}
	}
	for _, u := range r.Order {
		if v := r.Receiver[u]; v >= 0 {
			r.Area[v] += r.Area[u]
		}
	}
	return r
}
