package license

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/open-cmi/cmmns/module/dbkv"
	"github.com/open-cmi/cmmns/module/license/codec/serial"
)

const serialKVKey = "license-serial-record"

var (
	kvGet = dbkv.Get
	kvSet = dbkv.Set
)

type serialRecord struct {
	Code         string `json:"code"`
	ActivatedDay uint16 `json:"activated_day"`
	LastSeenDay  uint16 `json:"last_seen_day"`
	MAC          string `json:"mac"`
}

type kvActStore struct {
	mcode string
}

func newKVActStore(mcode string) *kvActStore {
	return &kvActStore{mcode: mcode}
}

func hasSerialRecord() bool {
	val, ok := kvGet(serialKVKey)
	return ok && val != ""
}

func (s *kvActStore) computeMAC(rec *serial.ActRecord) string {
	key := sha256.Sum256([]byte("flyover-act-store|" + s.mcode))
	h := hmac.New(sha256.New, key[:])
	fmt.Fprintf(h, "%s|%d|%d", rec.Code, rec.ActivatedDay, rec.LastSeenDay)
	return hex.EncodeToString(h.Sum(nil))
}

func (s *kvActStore) Load() (*serial.ActRecord, error) {
	raw, ok := kvGet(serialKVKey)
	if !ok || raw == "" {
		return nil, errors.New("serial activation record not found")
	}
	var rf serialRecord
	if err := json.Unmarshal([]byte(raw), &rf); err != nil {
		return nil, err
	}
	if rf.Code == "" {
		return nil, errors.New("invalid serial activation record")
	}
	rec := &serial.ActRecord{
		Code:         rf.Code,
		ActivatedDay: rf.ActivatedDay,
		LastSeenDay:  rf.LastSeenDay,
	}
	wantMAC := s.computeMAC(rec)
	gotBytes, err := hex.DecodeString(rf.MAC)
	wantBytes, _ := hex.DecodeString(wantMAC)
	if err != nil || !hmac.Equal(gotBytes, wantBytes) {
		return nil, errors.New("serial activation record tampered")
	}
	return rec, nil
}

func (s *kvActStore) Save(rec *serial.ActRecord) error {
	rf := serialRecord{
		Code:         rec.Code,
		ActivatedDay: rec.ActivatedDay,
		LastSeenDay:  rec.LastSeenDay,
		MAC:          s.computeMAC(rec),
	}
	data, err := json.Marshal(&rf)
	if err != nil {
		return err
	}
	return kvSet(serialKVKey, string(data))
}
