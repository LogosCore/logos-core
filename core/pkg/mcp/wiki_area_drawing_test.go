package mcp

import (
	"net/http"
	"strings"
	"testing"
)

func TestGetWikiDrawing(t *testing.T) {
	w := newWikiWorld(t)
	d := w.drawing(w.opB, "Network map") // viewer reads
	id := d.DocumentID.String()
	get := func(args getWikiDrawingArgs) (toolResult, error) {
		args.DocumentID = id
		return handleGetWikiDrawing(w.ctx(), w.server, args)
	}

	w.car.reply("/internal/drawing/diagram/read", map[string]any{
		"mermaid": "flowchart LR\n a --> b", "diagram": "a -> b", "nodes": 2, "edges": 1,
		"diagrams": []map[string]string{{"id": "s1", "type": "sequence", "mermaid": "sequenceDiagram"}},
		"others":   []map[string]any{{"id": "t1", "type": "text", "text": "note"}}, "othersTotal": 3,
	})
	res, err := get(getWikiDrawingArgs{})
	if err != nil {
		t.Fatal(err)
	}
	v := res.Payload.(drawingDiagramView)
	if v.Mermaid == "" || v.Diagram != "" || len(v.Diagrams) != 1 || v.Nodes != 2 || len(v.Notes) != 2 {
		t.Fatalf("mermaid view = %+v", v)
	}
	res, err = get(getWikiDrawingArgs{View: "diagram"})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(drawingDiagramView); v.Mermaid != "" || v.Diagram != "a -> b" || v.Diagrams != nil {
		t.Fatalf("older view = %+v", v)
	}

	w.car.reply("/internal/drawing/read", map[string]any{"elements": []map[string]any{
		{"id": "r1", "type": "rectangle", "x": 1.0, "width": 10.0},
		{"id": "a1", "type": "arrow", "points": []any{[]any{0.0, 0.0}}, "startBinding": map[string]any{"elementId": "r1"}},
	}})
	res, err = get(getWikiDrawingArgs{View: "outline"})
	if err != nil {
		t.Fatal(err)
	}
	ov := res.Payload.(drawingSceneView)
	if len(ov.Elements) != 2 || ov.Elements[1].StartBinding != "r1" || len(ov.Elements[1].Points) != 1 || ov.Elements[0].Width != 10 {
		t.Fatalf("outline = %+v", ov.Elements)
	}
	res, err = get(getWikiDrawingArgs{View: "full"})
	if err != nil {
		t.Fatal(err)
	}
	if fv := res.Payload.(drawingSceneView); len(fv.Full) != 2 {
		t.Fatalf("full = %+v", fv)
	}

	w.car.reply("/internal/drawing/read", map[string]any{"elements": []map[string]any{}})
	res, err = get(getWikiDrawingArgs{View: "outline"})
	if err != nil {
		t.Fatal(err)
	}
	if ev := res.Payload.(drawingSceneView); len(ev.Notes) != 1 || !strings.Contains(ev.Notes[0], "empty") {
		t.Fatalf("empty canvas = %+v", ev)
	}

	_, err = get(getWikiDrawingArgs{View: "svg"})
	mustRefuse(t, err, "unknown view")

	prose := w.page(w.opA, "Notes", nil)
	_, err = handleGetWikiDrawing(w.ctx(), w.server, getWikiDrawingArgs{DocumentID: prose.DocumentID.String()})
	mustRefuse(t, err, "not a drawing")

	w.car.answer("/internal/drawing/diagram/read", http.StatusInternalServerError, nil)
	if _, err := get(getWikiDrawingArgs{}); err == nil {
		t.Fatal("a sidecar fault was answered")
	}
	w.car.answer("/internal/drawing/read", http.StatusInternalServerError, nil)
	if _, err := get(getWikiDrawingArgs{View: "outline"}); err == nil {
		t.Fatal("a sidecar fault was answered")
	}

	foreign := w.drawing(w.opC, "Theirs")
	_, err = handleGetWikiDrawing(w.ctx(), w.server, getWikiDrawingArgs{DocumentID: foreign.DocumentID.String()})
	mustRefuse(t, err, "not a member")

	w.server.deps.Hocuspocus = nil
	_, err = get(getWikiDrawingArgs{})
	mustRefuse(t, err, "not configured")
}

func TestEditWikiDrawing(t *testing.T) {
	w := newWikiWorld(t)
	d := w.drawing(w.opA, "Network map")
	id := d.DocumentID.String()
	edit := func(args editWikiDrawingArgs) (toolResult, error) {
		args.DocumentID = id
		return handleEditWikiDrawing(w.ctx(), w.server, args)
	}
	rect := []map[string]any{{"type": "rectangle"}}

	w.car.reply("/internal/drawing/apply", map[string]any{"applied": 1, "watchers": 1, "warning": "stacked"})
	res, err := edit(editWikiDrawingArgs{Elements: rect})
	if err != nil {
		t.Fatal(err)
	}
	v := res.Payload.(drawingWriteView)
	if v.Mode != "add" || v.Applied != 1 || len(v.Notes) != 2 {
		t.Fatalf("add = %+v", v)
	}

	w.car.reply("/internal/drawing/apply", map[string]any{"applied": 0})
	res, err = edit(editWikiDrawingArgs{Mode: "delete", ElementIDs: []string{"gone"}})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(drawingWriteView); !strings.Contains(strings.Join(v.Notes, " "), "matched those ids") {
		t.Fatalf("a delete that matched nothing does not say so: %+v", v)
	}
	w.car.reply("/internal/drawing/apply", map[string]any{"applied": 1, "missing": []string{"x9"}})
	res, err = edit(editWikiDrawingArgs{Mode: "update", Elements: []map[string]any{{"type": "rectangle", "id": "r1"}, {"type": "text", "id": "x9"}}})
	if err != nil {
		t.Fatal(err)
	}
	if v := res.Payload.(drawingWriteView); !strings.Contains(strings.Join(v.Notes, " "), "x9") {
		t.Fatalf("a partial update does not name the missing id: %+v", v)
	}

	_, err = edit(editWikiDrawingArgs{Mode: "move", Elements: rect})
	mustRefuse(t, err, "unknown mode")
	_, err = edit(editWikiDrawingArgs{Mode: "delete"})
	mustRefuse(t, err, "element_ids")
	_, err = edit(editWikiDrawingArgs{Mode: "replace"})
	mustRefuse(t, err, "elements is required")

	w.car.answer("/internal/drawing/apply", http.StatusUnprocessableEntity, map[string]string{"error": "element 0 has no type"})
	_, err = edit(editWikiDrawingArgs{Elements: rect})
	mustRefuse(t, err, "element 0 has no type")
	if !isRefusal(err) {
		t.Fatalf("invalid elements are not a refusal: %v", err)
	}
	w.car.answer("/internal/drawing/apply", http.StatusInternalServerError, nil)
	if _, err = edit(editWikiDrawingArgs{Elements: rect}); err == nil || isRefusal(err) {
		t.Fatalf("a sidecar fault = %v", err)
	}

	prose := w.page(w.opA, "Notes", nil)
	_, err = handleEditWikiDrawing(w.ctx(), w.server, editWikiDrawingArgs{DocumentID: prose.DocumentID.String(), Elements: rect})
	mustRefuse(t, err, "not a drawing")
	viewer := w.drawing(w.opB, "Read only")
	_, err = handleEditWikiDrawing(w.ctx(), w.server, editWikiDrawingArgs{DocumentID: viewer.DocumentID.String(), Elements: rect})
	mustRefuse(t, err, "requires 'operator'")
}

func TestDrawWikiDiagram(t *testing.T) {
	w := newWikiWorld(t)
	d := w.drawing(w.opA, "Network map")
	id := d.DocumentID.String()
	draw := func(args drawWikiDiagramArgs) (toolResult, error) {
		args.DocumentID = id
		return handleDrawWikiDiagram(w.ctx(), w.server, args)
	}
	const flow = "flowchart LR\n ws01 --> dc01"

	w.car.reply("/internal/drawing/diagram/apply", map[string]any{
		"kind": "flowchart", "created": 2, "connected": 1, "nodes": 2, "edges": 1, "mermaid": flow,
		"warnings": []string{"dc01 has no class"}, "watchers": 1,
	})
	res, err := draw(drawWikiDiagramArgs{Diagram: flow})
	if err != nil {
		t.Fatal(err)
	}
	v := res.Payload.(diagramWriteView)
	if v.Mode != "merge" || v.Created != 2 || v.Notes[0] != "dc01 has no class" || !strings.Contains(strings.Join(v.Notes, " "), "operator saw") {
		t.Fatalf("draw = %+v", v)
	}

	w.car.answer("/internal/drawing/diagram/apply", http.StatusUnprocessableEntity, map[string]any{
		"problems": []map[string]any{{"line": 2, "message": "unknown class"}},
	})
	_, err = draw(drawWikiDiagramArgs{Diagram: flow, Mode: "replace"})
	mustRefuse(t, err, "unknown class", "Nothing was drawn")
	w.car.answer("/internal/drawing/diagram/apply", http.StatusInternalServerError, nil)
	if _, err = draw(drawWikiDiagramArgs{Diagram: flow}); err == nil || isRefusal(err) {
		t.Fatalf("a sidecar fault = %v", err)
	}

	_, err = draw(drawWikiDiagramArgs{Diagram: flow, Mode: "append"})
	mustRefuse(t, err, "unknown mode")
	_, err = draw(drawWikiDiagramArgs{Diagram: "  "})
	mustRefuse(t, err, "diagram is required")

	w.server.deps.Hocuspocus = nil
	_, err = draw(drawWikiDiagramArgs{Diagram: flow})
	mustRefuse(t, err, "not configured")
	_, err = handleEditWikiDrawing(w.ctx(), w.server, editWikiDrawingArgs{DocumentID: id, Elements: []map[string]any{{"type": "text"}}})
	mustRefuse(t, err, "not configured")
}
