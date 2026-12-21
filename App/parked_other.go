//go:build !windows

package main

type plService struct{}

var parkedLights plService

func (s *plService) Status() string { return "" }
func (s *plService) Running() bool  { return false }
func (s *plService) Start()         {}
func (s *plService) Stop()          {}
