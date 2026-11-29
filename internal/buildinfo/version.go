// Package buildinfo identifies the Jacquard software used to produce a report.
package buildinfo

import "runtime/debug"

// version can be set by release builds using -ldflags -X.
var version string

// Version returns the module version, or devel when build metadata is unavailable.
func Version() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		modules := append([]*debug.Module{&info.Main}, info.Deps...)
		for _, m := range modules {
			if m.Path == "github.com/open-and-sustainable/jacquard" {
				if m.Replace != nil {
					m = m.Replace
				}
				if m.Version != "" && m.Version != "(devel)" {
					return m.Version
				}
			}
		}
	}
	return "devel"
}
