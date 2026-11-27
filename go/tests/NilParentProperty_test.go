/*
© 2025 Sharon Aicler (saichler@gmail.com)

Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
You may obtain a copy of the License at:

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package tests

import (
	"testing"

	"github.com/saichler/l8ql/go/gsql/interpreter"
	"github.com/saichler/l8ql/go/gsql/interpreter/comparators"
	"github.com/saichler/l8reflect/go/reflect/introspecting"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/testtypes"
	"github.com/saichler/l8utils/go/utils/logger"
	"github.com/saichler/l8utils/go/utils/registry"
	"github.com/saichler/l8utils/go/utils/resources"
)

// A property whose path crosses a nil parent yields a nil value. Every
// comparator must treat it as the zero value instead of panicking with
// "interface conversion: interface {} is nil, not string".
func TestComparatorsNilLeftValue(t *testing.T) {
	cases := []struct {
		name  string
		cmp   interface{ Compare(a, b interface{}) bool }
		right string
		want  bool
	}{
		{"=", comparators.NewEqual(), "'Arista'", false},
		{"= nil", comparators.NewEqual(), "nil", true},
		{"!=", comparators.NewNotEqual(), "'Arista'", true},
		{">", comparators.NewGreaterThan(), "'Arista'", false},
		{">=", comparators.NewGreaterThanOrEqual(), "'Arista'", false},
		{"<", comparators.NewLessThan(), "'Arista'", true},
		{"<=", comparators.NewLessThanOrEqual(), "'Arista'", true},
		{"in", comparators.NewIN(), "[Arista,Cisco]", false},
		{"not in", comparators.NewNotIN(), "[Arista,Cisco]", true},
	}
	for _, c := range cases {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: nil left value panicked: %v", c.name, r)
				}
			}()
			if got := c.cmp.Compare(nil, c.right); got != c.want {
				t.Errorf("%s: Compare(nil, %s) = %v, want %v", c.name, c.right, got, c.want)
			}
		}()
	}
}

// The scale-test crash: "where equipmentinfo.vendor='Arista'" over a device
// whose equipmentinfo is nil. mySingle stands in for equipmentinfo. A nil
// parent must match exactly like a present parent with an empty field.
func TestQueryMatchNilParentStruct(t *testing.T) {
	res := nilParentResources()
	nilParent := &testtypes.TestProto{MyString: "x"}
	emptyField := &testtypes.TestProto{MyString: "x", MySingle: &testtypes.TestProtoSub{}}
	arista := &testtypes.TestProto{MyString: "x", MySingle: &testtypes.TestProtoSub{MyString: "Arista"}}

	for _, qs := range []string{
		"select * from testproto where mysingle.mystring='Arista'",
		"select * from testproto where mysingle.mystring!='Arista'",
		"select * from testproto where mysingle.mystring=nil",
		"select * from testproto where mysingle.mystring in [Arista,Cisco]",
		"select * from testproto where mysingle.mystring>'a'",
	} {
		q, err := interpreter.NewQuery(qs, res)
		if err != nil {
			t.Fatalf("%s: %v", qs, err)
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("%s: nil parent panicked: %v", qs, r)
				}
			}()
			if got, want := q.Match(nilParent), q.Match(emptyField); got != want {
				t.Errorf("%s: nil parent matched %v, empty field matched %v", qs, got, want)
			}
		}()
	}

	q, _ := interpreter.NewQuery("select * from testproto where mysingle.mystring='Arista'", res)
	if !q.Match(arista) {
		t.Error("a device with vendor Arista did not match")
	}
}

// nilParentResources builds resources without a security provider, so the
// test does not depend on the l8secure plugin.
func nilParentResources() ifs.IResources {
	res := resources.NewResources(logger.NewLoggerDirectImpl(&logger.FmtLogMethod{}))
	res.Set(registry.NewRegistry())
	res.Set(introspecting.NewIntrospect(res.Registry()))
	res.Introspector().Inspect(&testtypes.TestProto{})
	return res
}
