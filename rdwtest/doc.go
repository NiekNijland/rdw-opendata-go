// Package rdwtest provides test doubles for the rdw package.
//
// FakeRdw is a drop-in rdw.Client for application tests. It runs the real
// query builder and hydrator against seeded rows, so no HTTP is made.
// FakeTransport and FakeClock plug into rdw.WithTransport and rdw.WithClock.
package rdwtest
