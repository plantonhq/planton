// Package verify holds one verifier per OpenFGA kind: how to find, over OpenFGA's HTTP API, the
// object a module created, and what its destroy must leave behind.
package verify

import (
	"fmt"
	"net/url"

	"github.com/pkg/errors"
)

// TupleKey is a relationship tuple's identity, as OpenFGA's API spells it.
type TupleKey struct {
	User     string `json:"user"`
	Relation string `json:"relation"`
	Object   string `json:"object"`
}

// Ref locates one OpenFGA object: a store by its id, an authorization model by its store and id,
// a tuple by its store and key. Two refs are the same object exactly when they are equal.
type Ref struct {
	StoreID string
	ID      string
	Tuple   TupleKey
}

func (r Ref) String() string {
	switch {
	case r.Tuple != TupleKey{}:
		return fmt.Sprintf("tuple %s#%s@%s in store %s", r.Tuple.Object, r.Tuple.Relation, r.Tuple.User, r.StoreID)
	case r.StoreID != "":
		return fmt.Sprintf("model %s in store %s", r.ID, r.StoreID)
	default:
		return "store " + r.ID
	}
}

// API is OpenFGA's HTTP API as the verifiers call it, with the lane's key. Paths are relative to
// the server's root ("stores/01H...").
type API interface {
	// Get reads one object; exists is false when OpenFGA answers 404.
	Get(path string) (body map[string]interface{}, exists bool, err error)
	// Post sends body as JSON and returns the decoded answer.
	Post(path string, body interface{}) (map[string]interface{}, error)
	// Delete removes one object.
	Delete(path string) error
}

// Verifier checks one kind's object after deploy and after destroy.
type Verifier interface {
	// Locate builds the object's ref from the module's outputs and the store id the applied
	// manifest declares (empty for a store, which is its own).
	Locate(outputs map[string]interface{}, storeID string) (Ref, error)
	VerifyExists(api API, ref Ref) error
	// VerifyDestroyed asserts what the kind's destroy leaves, which is not always absence:
	// OpenFGA cannot delete an authorization model, so its destroy only forgets it.
	VerifyDestroyed(api API, ref Ref) error
}

// OutOfBandDeletable is implemented by the verifier of a kind OpenFGA can delete outright, so the
// out-of-band act (someone deletes the object behind the engine's back) applies to it.
type OutOfBandDeletable interface {
	DeleteOutOfBand(api API, ref Ref) error
}

// GetVerifier returns the verifier of a kind folder.
func GetVerifier(kind string) (Verifier, error) {
	switch kind {
	case "openfgastore":
		return storeVerifier{}, nil
	case "openfgaauthorizationmodel":
		return modelVerifier{}, nil
	case "openfgarelationshiptuple":
		return tupleVerifier{}, nil
	default:
		return nil, errors.Errorf("no OpenFGA verifier for kind %q", kind)
	}
}

// storeVerifier: a store is read by its id, and its destroy deletes it.
type storeVerifier struct{}

func (storeVerifier) Locate(outputs map[string]interface{}, _ string) (Ref, error) {
	id, err := output(outputs, "id", "openfgastore")
	return Ref{ID: id}, err
}

func storePath(ref Ref) string { return "stores/" + url.PathEscape(ref.ID) }

func (storeVerifier) VerifyExists(api API, ref Ref) error {
	return requireExists(api, storePath(ref), ref, "after deploy")
}

func (storeVerifier) VerifyDestroyed(api API, ref Ref) error {
	return requireAbsent(api, storePath(ref), ref)
}

func (storeVerifier) DeleteOutOfBand(api API, ref Ref) error {
	if err := api.Delete(storePath(ref)); err != nil {
		return errors.Wrapf(err, "deleting %s outside Planton", ref)
	}
	return errors.Wrap(requireAbsent(api, storePath(ref), ref), "after deleting it outside Planton")
}

// modelVerifier: a model is read in its store by its id. OpenFGA has no call that deletes one,
// so after destroy it must still read back: absence would fail every honest run.
type modelVerifier struct{}

func (modelVerifier) Locate(outputs map[string]interface{}, storeID string) (Ref, error) {
	id, err := output(outputs, "id", "openfgaauthorizationmodel")
	if err != nil {
		return Ref{}, err
	}
	if storeID == "" {
		return Ref{}, errors.New("openfgaauthorizationmodel: the applied manifest declares no spec.storeId.value")
	}
	return Ref{StoreID: storeID, ID: id}, nil
}

func modelPath(ref Ref) string {
	return "stores/" + url.PathEscape(ref.StoreID) + "/authorization-models/" + url.PathEscape(ref.ID)
}

func (modelVerifier) VerifyExists(api API, ref Ref) error {
	return requireExists(api, modelPath(ref), ref, "after deploy")
}

func (modelVerifier) VerifyDestroyed(api API, ref Ref) error {
	return errors.Wrap(requireExists(api, modelPath(ref), ref, "after destroy"),
		"OpenFGA cannot delete an authorization model, so destroy only forgets it")
}

// tupleVerifier: a tuple has no id; it is read in its store by its exact key, and its destroy
// deletes it.
type tupleVerifier struct{}

func (tupleVerifier) Locate(outputs map[string]interface{}, storeID string) (Ref, error) {
	var key TupleKey
	var err error
	if key.User, err = output(outputs, "user", "openfgarelationshiptuple"); err != nil {
		return Ref{}, err
	}
	if key.Relation, err = output(outputs, "relation", "openfgarelationshiptuple"); err != nil {
		return Ref{}, err
	}
	if key.Object, err = output(outputs, "object", "openfgarelationshiptuple"); err != nil {
		return Ref{}, err
	}
	if storeID == "" {
		return Ref{}, errors.New("openfgarelationshiptuple: the applied manifest declares no spec.storeId.value")
	}
	return Ref{StoreID: storeID, Tuple: key}, nil
}

// tupleExists reads the tuple with its full key, which OpenFGA answers with at most that tuple.
func tupleExists(api API, ref Ref) (bool, error) {
	answer, err := api.Post("stores/"+url.PathEscape(ref.StoreID)+"/read", map[string]interface{}{"tuple_key": ref.Tuple})
	if err != nil {
		return false, errors.Wrapf(err, "reading %s", ref)
	}
	tuples, _ := answer["tuples"].([]interface{})
	for _, t := range tuples {
		tuple, _ := t.(map[string]interface{})
		key, _ := tuple["key"].(map[string]interface{})
		if key["user"] == ref.Tuple.User && key["relation"] == ref.Tuple.Relation && key["object"] == ref.Tuple.Object {
			return true, nil
		}
	}
	return false, nil
}

func (tupleVerifier) VerifyExists(api API, ref Ref) error {
	exists, err := tupleExists(api, ref)
	if err != nil {
		return err
	}
	if !exists {
		return errors.Errorf("%s not found after deploy", ref)
	}
	return nil
}

func (tupleVerifier) VerifyDestroyed(api API, ref Ref) error {
	exists, err := tupleExists(api, ref)
	if err != nil {
		return err
	}
	if exists {
		return errors.Errorf("%s still exists after destroy, which deletes it", ref)
	}
	return nil
}

func (v tupleVerifier) DeleteOutOfBand(api API, ref Ref) error {
	body := map[string]interface{}{"deletes": map[string]interface{}{"tuple_keys": []TupleKey{ref.Tuple}}}
	if _, err := api.Post("stores/"+url.PathEscape(ref.StoreID)+"/write", body); err != nil {
		return errors.Wrapf(err, "deleting %s outside Planton", ref)
	}
	return errors.Wrap(v.VerifyDestroyed(api, ref), "after deleting it outside Planton")
}

func requireExists(api API, path string, ref Ref, when string) error {
	_, exists, err := api.Get(path)
	if err != nil {
		return errors.Wrapf(err, "reading %s %s", ref, when)
	}
	if !exists {
		return errors.Errorf("%s not found %s", ref, when)
	}
	return nil
}

func requireAbsent(api API, path string, ref Ref) error {
	_, exists, err := api.Get(path)
	if err != nil {
		return errors.Wrapf(err, "reading %s after destroy", ref)
	}
	if exists {
		return errors.Errorf("%s still exists after destroy, which deletes it", ref)
	}
	return nil
}

func output(outputs map[string]interface{}, name, kind string) (string, error) {
	v, _ := outputs[name].(string)
	if v == "" {
		return "", errors.Errorf("%s: no %s found in the outputs", kind, name)
	}
	return v, nil
}
