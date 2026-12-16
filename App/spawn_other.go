//go:build !windows

package main

import "fmt"

type spawner struct{}

var police spawner

func (s *spawner) Status() string { return "" }
func (s *spawner) Clear()         {}
func (s *spawner) Spawn(titles []string, dist float64) error {
	return fmt.Errorf("spawning needs Windows and MSFS 2024")
}
