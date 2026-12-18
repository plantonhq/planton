package tekton

import (
	"fmt"

	"sigs.k8s.io/yaml"
)

// The platform's CPU pin. A build's tools size their worker pools from the
// CPUs they may run on, never from a CPU cap, so the platform's pipeline
// compiler puts the pin step (steps/cpu-pin.yaml) first in every task it
// compiles and starts every later step through the pin that step leaves in
// the task's pin volume. The pin also starts the step measure beside each
// step, which writes what the task used into its usage result. These names
// are the contract between that step and the compiler that wraps the other
// steps.
const (
	// PinStepName is the name of the pin step and of its volume in every
	// compiled task; a task's own step or volume may not use it.
	PinStepName = "platform-cpu-pin"

	// PinMountPath is where the pin volume is mounted in every step.
	PinMountPath = "/platform/cpu-pin"

	// PinBusyboxPath is the platform's own busybox, so a wrapped step runs
	// the pin whatever its image holds.
	PinBusyboxPath = PinMountPath + "/busybox"

	// PinScriptPath is the pin: `pin -- PROGRAM [ARGS...]` pins the step to
	// as many CPUs as its cap and execs PROGRAM.
	PinScriptPath = PinMountPath + "/pin"

	// PinScriptsDir is where a wrapped script step writes its own script
	// before the pin execs it.
	PinScriptsDir = PinMountPath + "/scripts"

	// UsageResultName is the task result every compiled task declares and the
	// step measure writes: one line saying what the task's steps used, read
	// from each step's own cgroup. A task's own result may not use the name.
	UsageResultName = "platform-usage"

	// UsageResultEnv names, on every wrapped step, the path of the task's
	// usage result; the pin starts the step measure only when it is set.
	UsageResultEnv = "PLATFORM_USAGE_RESULT"

	// StepNameEnv names, on every wrapped step, the step's own name, under
	// which the step measure keeps that step's reading.
	StepNameEnv = "PLATFORM_STEP"

	// SidecarsEnv names, on the pin step, the task's sidecars, which no step
	// measure sees; the task's reading counts them.
	SidecarsEnv = "PLATFORM_SIDECARS"

	// UnpinnedStepsEnv names, on the pin step, the steps that run their
	// image's own entrypoint and so are neither pinned nor measured.
	UnpinnedStepsEnv = "PLATFORM_UNPINNED_STEPS"
)

// PinStep returns the pin step as a Tekton step: its name, its image, its
// script and its mount of the pin volume.
func PinStep() (map[string]any, error) {
	raw, err := contentFS.ReadFile("steps/cpu-pin.yaml")
	if err != nil {
		return nil, fmt.Errorf("reading the embedded pin step: %w", err)
	}
	var doc struct {
		Spec map[string]any `json:"spec"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parsing the embedded pin step: %w", err)
	}
	step := map[string]any{"name": PinStepName}
	for key, value := range doc.Spec {
		step[key] = value
	}
	return step, nil
}
