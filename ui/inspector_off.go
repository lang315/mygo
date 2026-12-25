//go:build mygo_noinspector

package ui

import "errors"

// Builds with mygo_noinspector (production builds of mygo build) have no
// inspector: the engine's calls of it (engine.insp) are left out whole.
const inspectorBuilt = false

func (e *engine) inspectable() bool                                               { return false }
func (e *engine) leaveNote(nodeID, string, func(InspectorState) []InspectorField) {}
func (e *engine) dropNote(nodeID)                                                 {}
func (t *Tester) inspect(string) error {
	return errors.New("ui: the inspector is built out (mygo_noinspector)")
}

// inspectStrayPlace is the inspector's (inspector.go): never called here.
func inspectStrayPlace() {}
