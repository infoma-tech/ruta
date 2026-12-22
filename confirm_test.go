package ruta

import "testing"

func TestConfirmAttrs(t *testing.T) {
	c := Confirm{Question: "Delete?", ConfirmLabel: "Delete", Tone: Danger}
	form := c.FormAttrs()
	if form["data-ruta-confirm"] != "Delete?" || form["data-ruta-confirm-label"] != "Delete" || form["data-ruta-confirm-tone"] != "danger" {
		t.Fatalf("form attrs: %v", form)
	}
	if _, ok := form["data-ruta-confirm-cancel"]; ok {
		t.Fatalf("cancel label set without CancelLabel: %v", form)
	}
	off := Confirm{Question: "Disable?", ConfirmLabel: "Disable", CancelLabel: "Keep"}.OffAttrs()
	if off["data-ruta-confirm-off"] != "Disable?" || off["data-ruta-confirm-off-cancel"] != "Keep" {
		t.Fatalf("off attrs: %v", off)
	}
	if _, ok := off["data-ruta-confirm-off-tone"]; ok {
		t.Fatalf("tone set for a neutral confirm: %v", off)
	}
}
