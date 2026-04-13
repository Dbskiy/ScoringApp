package external

type MultiCloser struct {
	MVD        *MVDClient
	FSSP       *FSSPClient
	Bankruptcy *BankruptcyClient
	FNS        *FNSEmployerClient
	BKI        *BKIClient
}

func (m *MultiCloser) CloseAll() {
	if m.MVD != nil {
		_ = m.MVD.Close()
	}
	if m.FSSP != nil {
		_ = m.FSSP.Close()
	}
	if m.Bankruptcy != nil {
		_ = m.Bankruptcy.Close()
	}
	if m.FNS != nil {
		_ = m.FNS.Close()
	}
	if m.BKI != nil {
		_ = m.BKI.Close()
	}
}
