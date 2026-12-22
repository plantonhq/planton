package verify

import (
	"strings"
	"testing"
)

// fakeAPI answers from a table of readable paths and a set of tuples per store, and records the
// paths it was asked for, so the tests pin the exact API path each ref becomes.
type fakeAPI struct {
	objects map[string]bool
	tuples  map[string][]TupleKey // store id -> tuples
	asked   []string
	deleted []string
}

func (f *fakeAPI) Get(path string) (map[string]interface{}, bool, error) {
	f.asked = append(f.asked, "GET "+path)
	if f.objects[path] {
		return map[string]interface{}{}, true, nil
	}
	return nil, false, nil
}

func (f *fakeAPI) Post(path string, body interface{}) (map[string]interface{}, error) {
	f.asked = append(f.asked, "POST "+path)
	store := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(path, "stores/"), "/read"), "/write")
	request := body.(map[string]interface{})
	if key, ok := request["tuple_key"].(TupleKey); ok {
		var tuples []interface{}
		for _, t := range f.tuples[store] {
			if t == key {
				tuples = append(tuples, map[string]interface{}{"key": map[string]interface{}{"user": t.User, "relation": t.Relation, "object": t.Object}})
			}
		}
		return map[string]interface{}{"tuples": tuples}, nil
	}
	deletes := request["deletes"].(map[string]interface{})["tuple_keys"].([]TupleKey)
	var kept []TupleKey
	for _, t := range f.tuples[store] {
		if t != deletes[0] {
			kept = append(kept, t)
		}
	}
	f.tuples[store] = kept
	return map[string]interface{}{}, nil
}

func (f *fakeAPI) Delete(path string) error {
	f.deleted = append(f.deleted, path)
	delete(f.objects, path)
	return nil
}

func TestEveryOpenFgaKindHasAVerifier(t *testing.T) {
	for _, kind := range []string{"openfgastore", "openfgaauthorizationmodel", "openfgarelationshiptuple"} {
		if _, err := GetVerifier(kind); err != nil {
			t.Error(err)
		}
	}
	if _, err := GetVerifier("openfgaunknown"); err == nil {
		t.Error("an unknown kind must be refused")
	}
}

func TestStore_ExistsThenGone(t *testing.T) {
	v, _ := GetVerifier("openfgastore")
	ref, err := v.Locate(map[string]interface{}{"id": "01STORE", "name": "s"}, "")
	if err != nil || ref != (Ref{ID: "01STORE"}) {
		t.Fatalf("a store is located by its id output, got %v %v", ref, err)
	}
	api := &fakeAPI{objects: map[string]bool{"stores/01STORE": true}}
	if err := v.VerifyExists(api, ref); err != nil {
		t.Fatal(err)
	}
	if api.asked[0] != "GET stores/01STORE" {
		t.Errorf("read %q", api.asked[0])
	}
	if err := v.VerifyDestroyed(api, ref); err == nil || !strings.Contains(err.Error(), "still exists after destroy") {
		t.Errorf("a store that survives destroy must fail, got %v", err)
	}
	if err := v.(OutOfBandDeletable).DeleteOutOfBand(api, ref); err != nil || api.deleted[0] != "stores/01STORE" {
		t.Errorf("the out-of-band act deletes the store, got %v %v", api.deleted, err)
	}
	if err := v.VerifyDestroyed(api, ref); err != nil {
		t.Errorf("a deleted store passes, got %v", err)
	}
	if _, err := v.Locate(map[string]interface{}{}, ""); err == nil {
		t.Error("a store with no id output must be refused")
	}
}

// OpenFGA cannot delete a model: after destroy it must still read back.
func TestModel_StaysAfterDestroy(t *testing.T) {
	v, _ := GetVerifier("openfgaauthorizationmodel")
	if _, err := v.Locate(map[string]interface{}{"id": "01MODEL"}, ""); err == nil || !strings.Contains(err.Error(), "storeId") {
		t.Errorf("a model without the manifest's store must be refused, got %v", err)
	}
	ref, err := v.Locate(map[string]interface{}{"id": "01MODEL"}, "01STORE")
	if err != nil {
		t.Fatal(err)
	}
	api := &fakeAPI{objects: map[string]bool{"stores/01STORE/authorization-models/01MODEL": true}}
	if err := v.VerifyExists(api, ref); err != nil {
		t.Fatal(err)
	}
	if err := v.VerifyDestroyed(api, ref); err != nil {
		t.Errorf("a model that reads back after destroy passes, got %v", err)
	}
	delete(api.objects, "stores/01STORE/authorization-models/01MODEL")
	if err := v.VerifyExists(api, ref); err == nil || !strings.Contains(err.Error(), "not found after deploy") {
		t.Errorf("a missing model must fail, got %v", err)
	}
	if err := v.VerifyDestroyed(api, ref); err == nil || !strings.Contains(err.Error(), "cannot delete") {
		t.Errorf("a model gone after destroy is not what OpenFGA does, got %v", err)
	}
	if _, ok := v.(OutOfBandDeletable); ok {
		t.Error("a model cannot be deleted, so the out-of-band act must not apply")
	}
}

func TestTuple_ExistsThenGone(t *testing.T) {
	v, _ := GetVerifier("openfgarelationshiptuple")
	outputs := map[string]interface{}{"user": "user:anne", "relation": "viewer", "object": "document:budget"}
	ref, err := v.Locate(outputs, "01STORE")
	if err != nil {
		t.Fatal(err)
	}
	key := TupleKey{User: "user:anne", Relation: "viewer", Object: "document:budget"}
	if ref != (Ref{StoreID: "01STORE", Tuple: key}) {
		t.Fatalf("a tuple is located by its key in the manifest's store, got %v", ref)
	}
	other := TupleKey{User: "user:bob", Relation: "viewer", Object: "document:budget"}
	api := &fakeAPI{tuples: map[string][]TupleKey{"01STORE": {other}}}
	if err := v.VerifyExists(api, ref); err == nil || !strings.Contains(err.Error(), "not found after deploy") {
		t.Errorf("another tuple in the store is not this one, got %v", err)
	}
	api.tuples["01STORE"] = append(api.tuples["01STORE"], key)
	if err := v.VerifyExists(api, ref); err != nil {
		t.Fatal(err)
	}
	if api.asked[0] != "POST stores/01STORE/read" {
		t.Errorf("read %q", api.asked[0])
	}
	if err := v.VerifyDestroyed(api, ref); err == nil || !strings.Contains(err.Error(), "still exists after destroy") {
		t.Errorf("a tuple that survives destroy must fail, got %v", err)
	}
	if err := v.(OutOfBandDeletable).DeleteOutOfBand(api, ref); err != nil {
		t.Fatal(err)
	}
	if len(api.tuples["01STORE"]) != 1 || api.tuples["01STORE"][0] != other {
		t.Errorf("the out-of-band act deletes exactly the tuple, left %v", api.tuples["01STORE"])
	}
	if _, err := v.Locate(map[string]interface{}{"user": "user:anne", "relation": "viewer"}, "01STORE"); err == nil {
		t.Error("a tuple with no object output must be refused")
	}
}
