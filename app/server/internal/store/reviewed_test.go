package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestSetReviewedMarksOneDocumentAndTakesTheMarkOff(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	docs := addNamed(t, s, "a.xlsx", "b.pptx")
	if docs[0].Reviewed {
		t.Fatal("a document just added is marked reviewed")
	}
	got, err := s.SetReviewed(context.Background(), docs[0].ID, true)
	want := docs[0]
	want.Reviewed = true
	if err != nil || got != want {
		t.Errorf("SetReviewed = %#v, %v; want %#v", got, err, want)
	}
	if other, err := s.Document(context.Background(), docs[1].ID); err != nil || other.Reviewed {
		t.Errorf("the other document = %#v, %v; want it unmarked", other, err)
	}
	if got, err := s.SetReviewed(context.Background(), docs[0].ID, false); err != nil || got.Reviewed {
		t.Errorf("SetReviewed false = %#v, %v; want the mark off", got, err)
	}
}

func TestSetReviewedOfNoSuchDocument(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "app.db"))
	if _, err := s.SetReviewed(context.Background(), 99, true); !errors.Is(err, ErrNoDocument) {
		t.Errorf("SetReviewed of no document: %v, want ErrNoDocument", err)
	}
}
