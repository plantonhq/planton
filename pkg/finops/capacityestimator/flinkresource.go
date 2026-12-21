package capacityestimator

import (
	"regexp"
	"strconv"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"
)

// flinkCPUMemory reads a Flink Resource (flinkResourceMessage) as one
// requests-or-limits block: Flink requests and limits a pod alike. An unset
// field reads its declared default (options.default), the size the modules
// send. Memory is returned as a Kubernetes quantity: a Flink memory size
// ("2048m", "2g": binary multiples, case-insensitive) is rewritten, and a
// Kubernetes quantity ("2Gi") passes as written.
func flinkCPUMemory(resource protoreflect.Message) (string, string) {
	fields := resource.Descriptor().Fields()
	cpu, memory := "", ""
	if fd := fields.ByName("cpu"); fd != nil {
		if resource.Has(fd) {
			cpu = strconv.FormatFloat(resource.Get(fd).Float(), 'f', -1, 64)
		} else {
			cpu = declaredDefaultString(fd)
		}
	}
	if fd := fields.ByName("memory"); fd != nil {
		if resource.Has(fd) {
			memory = resource.Get(fd).String()
		} else {
			memory = declaredDefaultString(fd)
		}
	}
	return cpu, flinkMemoryQuantity(memory)
}

// flinkMemorySize is Flink's MemorySize grammar: a number and a unit of
// bytes, kibibytes, mebibytes, gibibytes or tebibytes.
var flinkMemorySize = regexp.MustCompile(`(?i)^\s*([0-9]+)\s*(b|bytes|k|kb|kibibytes|m|mb|mebibytes|g|gb|gibibytes|t|tb|tebibytes)\s*$`)

// flinkMemoryQuantity rewrites a Flink memory size as the Kubernetes
// quantity Flink requests for it; anything else is returned as written.
func flinkMemoryQuantity(text string) string {
	m := flinkMemorySize.FindStringSubmatch(text)
	if m == nil {
		return text
	}
	unit := map[byte]string{'b': "", 'k': "Ki", 'm': "Mi", 'g': "Gi", 't': "Ti"}[strings.ToLower(m[2])[0]]
	return m[1] + unit
}
