package config

import "testing"

func TestCardCatalogInit(t *testing.T) {
	c := &CardCatalog{}
	if err := c.Init("../../data"); err != nil {
		t.Fatal(err)
	}
	if len(c.Low) != 40 || len(c.Medium) != 30 || len(c.High) != 20 {
		t.Fatalf("card count low=%d medium=%d high=%d", len(c.Low), len(c.Medium), len(c.High))
	}
	card := c.Get("LOW", "early_sleep")
	if card == nil {
		t.Fatal("early_sleep not found")
	}
	if card.Title == "" || card.Level != "LOW" {
		t.Fatalf("unexpected card: %+v", card)
	}
	if len(c.Codes("LOW")) != 40 {
		t.Fatalf("low codes=%d", len(c.Codes("LOW")))
	}
}
