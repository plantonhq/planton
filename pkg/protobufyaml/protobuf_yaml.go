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

// protoPrefix is protobuf-go's "proto: (line x:y): " error prefix. The
// separator after "proto:" is deliberately unstable: protobuf-go writes a
// plain space or a non-breaking space (U+00A0), chosen per binary, so that
// no caller matches its messages by text. Both spaces are matched, and the
// position is optional.
var protoPrefix = regexp.MustCompile(`^proto:[\s\x{00a0}]*(\(line \d+:\d+\):[\s\x{00a0}]*)?`)

// TrimProtoPrefix removes protobuf-go's "proto: (line x:y): " prefix, the
// part of a load error that names a position in an intermediate JSON
// translation no author can look at.
func TrimProtoPrefix(msg string) string {
	if !strings.HasPrefix(msg, "proto:") {
		return msg // already clean
	}
	return protoPrefix.ReplaceAllString(msg, "")
}
