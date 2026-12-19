package service

import "testing"

func TestLocalNames(t *testing.T) {
	setupSettingTestDB(t)
	s := &SettingService{}
	if s.SetLocalName("8.8.8.8", "public") == nil {
		t.Fatal("public")
	}
	if err := s.SetLocalName("::ffff:10.30.3.1", " تهران "); err != nil {
		t.Fatal(err)
	}
	if err := s.SetLocalName("10.30.2.1", "other"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetLocalName("10.30.2.1", ""); err != nil {
		t.Fatal(err)
	}
	n, e := (&SettingService{}).localNames()
	if e != nil || len(n) != 1 || n["10.30.3.1"] != "تهران" {
		t.Fatal(n, e)
	}
}
