//go:build !darwin || !arm64

package telemetry

import "io"

func sensorLoop(io.Writer) {}
