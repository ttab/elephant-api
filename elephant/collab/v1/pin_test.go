package collabv1_test

import (
	"testing"

	collabv1 "github.com/ttab/elephant-api/elephant/collab/v1"
	environmentv1 "github.com/ttab/elephant-api/elephant/environment/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// MirrorPin promises the fields and numbers of elephant.environment.v1.Pin,
// so that a pin read from the environment service decodes unchanged.
func TestMirrorPinMatchesEnvironmentPin(t *testing.T) {
	pin := (&environmentv1.Pin{}).ProtoReflect().Descriptor()
	mirror := (&collabv1.MirrorPin{}).ProtoReflect().Descriptor()

	requireSameFields(t, pin, mirror)
	requireSameFields(t, mirror, pin)

	data, err := proto.Marshal(&environmentv1.Pin{
		ManifestSha256:       "manifest",
		SigningIdentity:      "SHA256:identity",
		CapturedAt:           "2026-12-18T12:00:00Z",
		MirrorSha256:         "mirror",
		CoreWasmSha256:       "wasm",
		CorePageSha256:       "page",
		FormatVersion:        3,
		PageInterfaceVersion: 2,
	})
	if err != nil {
		t.Fatalf("marshal the environment pin: %v", err)
	}

	var got collabv1.MirrorPin

	err = proto.Unmarshal(data, &got)
	if err != nil {
		t.Fatalf("unmarshal as a mirror pin: %v", err)
	}

	want := &collabv1.MirrorPin{
		ManifestSha256:       "manifest",
		SigningIdentity:      "SHA256:identity",
		CapturedAt:           "2026-12-18T12:00:00Z",
		MirrorSha256:         "mirror",
		CoreWasmSha256:       "wasm",
		CorePageSha256:       "page",
		FormatVersion:        3,
		PageInterfaceVersion: 2,
	}

	if !proto.Equal(&got, want) {
		t.Fatalf("decoded %v, want %v", &got, want)
	}

	if len(got.ProtoReflect().GetUnknown()) != 0 {
		t.Fatal("the environment pin left unknown fields in the mirror pin")
	}
}

// requireSameFields fails unless every field of from is in to under the same
// number, name, cardinality and type.
func requireSameFields(t *testing.T, from, to protoreflect.MessageDescriptor) {
	t.Helper()

	fields := from.Fields()

	if fields.Len() == 0 {
		t.Fatalf("%s has no fields", from.FullName())
	}

	for i := range fields.Len() {
		want := fields.Get(i)
		got := to.Fields().ByNumber(want.Number())

		if got == nil {
			t.Errorf("%s has no field %d; %s has %s",
				to.FullName(), want.Number(), from.FullName(), want.Name())

			continue
		}

		if got.Name() != want.Name() {
			t.Errorf("%s field %d is %s, %s's is %s",
				to.FullName(), want.Number(), got.Name(),
				from.FullName(), want.Name())
		}

		if d := fieldShape(got); d != fieldShape(want) {
			t.Errorf("%s.%s is %s, %s's is %s",
				to.FullName(), got.Name(), d,
				from.FullName(), fieldShape(want))
		}
	}
}

// fieldShape describes what decides a field's wire encoding and Go type: its
// cardinality and kind, and a map's key and value kinds.
func fieldShape(f protoreflect.FieldDescriptor) string {
	if f.IsMap() {
		return "map<" + f.MapKey().Kind().String() + ", " +
			f.MapValue().Kind().String() + ">"
	}

	return f.Cardinality().String() + " " + f.Kind().String()
}
