package protobufyaml

import (
	"os"
	"regexp"
	"strings"

	"github.com/pkg/errors"
	"github.com/plantonhq/planton/pkg/fileutil"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// Load reads a YAML file into obj: the YAML becomes JSON, Kubernetes'
// spellings become the message's own shapes, and protojson loads the result.
func Load(inputFile string, obj proto.Message) error {
	isExists, err := fileutil.IsExists(inputFile)
	if err != nil {
		return errors.Wrapf(err, "failed to check file: %s", inputFile)
	}
	if !isExists {
		return errors.New("file does not exist")
	}
	inputFileBytes, err := os.ReadFile(inputFile)
	if err != nil {
		return errors.Wrap(err, "failed to read input file")
	}
	return LoadYamlBytes(inputFileBytes, obj)
}

// LoadYamlBytes loads in-memory YAML into obj the same way Load loads a file.
func LoadYamlBytes(yamlBytes []byte, obj proto.Message) error {
	jsonBytes, err := YAMLToJSON(yamlBytes)
	if err != nil {
		return errors.Wrap(err, "failed to load yaml to json")
	}
	jsonBytes, err = NormalizeKubernetesSpelling(jsonBytes, obj.ProtoReflect().Descriptor())
	if err != nil {
		return errors.Wrap(err, "failed to accept kubernetes spelling")
	}
	if err := protojson.Unmarshal(jsonBytes, obj); err != nil {
		return errors.New(TrimProtoPrefix(err.Error()))
	}
	return nil
}

// TrimProtoPrefix removes the "proto: (line x:y): " prefix if present.
func TrimProtoPrefix(msg string) string {
	const marker = "proto:"
	if !strings.HasPrefix(msg, marker) {
		return msg // already clean
	}
	// proto: (line 12:34): <-- tolerate extra spaces
	re := regexp.MustCompile(`^proto:\s*\(line \d+:\d+\):\s*`)
	return re.ReplaceAllString(msg, "")
}
