// Package bad holds API types the generator must refuse.
package bad

type Untagged struct{ Name string }

type FetchAPI struct{}

func (FetchAPI) FetchCard() {}

type TwoResultsAPI struct{}

func (TwoResultsAPI) GetPair() (string, int, error) { return "", 0, nil }

type UntaggedAPI struct{}

func (UntaggedAPI) GetUntagged() Untagged { return Untagged{} }

type ChanAPI struct{}

func (ChanAPI) GetChan() chan int { return nil }

type IntKeyAPI struct{}

func (IntKeyAPI) GetMap() map[int]string { return nil }
