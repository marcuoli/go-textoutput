package textoutput

import (
	"bytes"
	"errors"
	"math/rand"
	"strings"
	"testing"
)

func TestSpacePlanCountMatchesExistingFormatter(t *testing.T) {
	cases := [][]TableColumn{
		{{Header: "A"}, {Header: "B", Alignment: AlignRight}},
		{{Header: "long heading", Width: 1}, {Header: "数字", Width: 3, Alignment: AlignRight}, {Header: "tail", Width: 2}},
		{{Header: "A"}, {Header: "B"}},
	}
	rows := [][]string{{"界a\u0301🙂", "👩‍👩‍👧‍👦"}, {"é", "long text"}, {"", "界"}}
	for _, columns := range cases {
		for _, headings := range []bool{false, true} {
			var accepted [][]string
			plan, err := NewSpaceTablePlan(columns, headings)
			if err != nil {
				t.Fatal(err)
			}
			for _, source := range rows {
				row := make([]string, len(columns))
				copy(row, source)
				accepted = append(accepted, row)
				old := plan
				oldSize := old.Size()
				plan, err = plan.Append(row)
				if err != nil {
					t.Fatal(err)
				}
				var want, got bytes.Buffer
				if err := WriteSpaceTable(&want, columns, accepted, headings); err != nil {
					t.Fatal(err)
				}
				if err := plan.Render(&got); err != nil {
					t.Fatal(err)
				}
				if plan.Size() != want.Len() || !bytes.Equal(want.Bytes(), got.Bytes()) {
					t.Fatalf("plan size=%d emitted=%d want=%d\ngot=%q\nwant=%q", plan.Size(), got.Len(), want.Len(), got.String(), want.String())
				}
				if old.Size() != oldSize {
					t.Fatal("append mutated previous plan")
				}
			}
		}
	}
}
func TestSpacePlanAdmissionAccountingDoesNotRevisitPriorRows(t *testing.T) {
	plan, _ := NewSpaceTablePlan([]TableColumn{{Header: "A"}, {Header: "B", Width: 3}}, true)
	for i := 0; i < 100000; i++ {
		var err error
		plan, err = plan.Append([]string{"value", "wrapped value"})
		if err != nil {
			t.Fatal(err)
		}
	}
	if plan.layoutCells > 200010 {
		t.Fatalf("revisited prior rows: %d cell layouts", plan.layoutCells)
	}
}

func TestSpacePlanRepeatedExceptionalUnicodeIsLinear(t *testing.T) {
	plan, _ := NewSpaceTablePlan([]TableColumn{{Header: "A"}, {Header: "B"}}, true)
	for i := 0; i < 100000; i++ {
		plan, _ = plan.Append([]string{"x", "👩‍👩‍👧‍👦"})
	}
	if plan.layoutCells != 200000 {
		t.Fatalf("constant-width Unicode rescanned prior rows: %d", plan.layoutCells)
	}
	var emitted bytes.Buffer
	if err := plan.Render(&emitted); err != nil {
		t.Fatal(err)
	}
	if plan.Size() != emitted.Len() {
		t.Fatal("Unicode accounting diverged")
	}
}

func TestSpacePlanBoundsExceptionalRewrapBeforeCandidateCommit(t *testing.T) {
	plan, _ := NewSpaceTablePlan([]TableColumn{{Header: "A"}}, false)
	plan, _ = plan.WithLayoutWorkBudget(100, 0)
	plan, _ = plan.Append([]string{strings.Repeat("👩‍", 10) + "👩"})
	plan, err := plan.Append([]string{"wide"})
	if err != nil {
		t.Fatal(err)
	}
	before := plan.Size()
	var old bytes.Buffer
	_ = plan.Render(&old)
	_, err = plan.Append([]string{"wider"})
	var capacity LayoutWorkCapacityError
	if !errors.As(err, &capacity) || capacity.ExaminedBytes != 74 || capacity.RequiredBytes != 148 || capacity.LimitBytes != 100 {
		t.Fatalf("wrong deterministic work capacity: %+v %v", capacity, err)
	}
	var retained bytes.Buffer
	_ = plan.Render(&retained)
	if plan.Size() != before || !bytes.Equal(old.Bytes(), retained.Bytes()) {
		t.Fatal("rejected candidate mutated accepted Unicode rows")
	}
}

func TestSpacePlanDeterministicFormatterEquivalence(t *testing.T) {
	random := rand.New(rand.NewSource(622))
	alphabet := []rune("abc 界🙂é\u0301\u200d")
	text := func() string {
		v := make([]rune, random.Intn(24))
		for i := range v {
			v[i] = alphabet[random.Intn(len(alphabet))]
		}
		return string(v)
	}
	for example := 0; example < 500; example++ {
		columns := make([]TableColumn, 1+random.Intn(5))
		for i := range columns {
			columns[i] = TableColumn{Header: text(), Width: random.Intn(6), Alignment: TableAlignment(random.Intn(2))}
		}
		headings := random.Intn(2) == 1
		plan, _ := NewSpaceTablePlan(columns, headings)
		var rows [][]string
		for r := 0; r < 12; r++ {
			row := make([]string, len(columns))
			for i := range row {
				row[i] = text()
			}
			rows = append(rows, row)
			var err error
			plan, err = plan.Append(row)
			if err != nil {
				t.Fatal(err)
			}
			var expected, actual bytes.Buffer
			_ = WriteSpaceTable(&expected, columns, rows, headings)
			_ = plan.Render(&actual)
			if plan.Size() != expected.Len() || !bytes.Equal(expected.Bytes(), actual.Bytes()) {
				t.Fatalf("example %d row %d count=%d rendered=%d expected=%d", example, r, plan.Size(), actual.Len(), expected.Len())
			}
		}
	}
}
