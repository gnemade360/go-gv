package store

import (
	"github.com/gnemade360/go-gv/internal/locker"
)

type Store struct {
	valBool    *bool
	valString  *string
	valFloat32 *float32
	valFloat64 *float64
	valInt64   *int64
	valInt32   *int32
	valInt16   *int16
	valInt8    *int8
	valInt     *int
	valUint    *uint
	valUint8   *uint8
	valUint16  *uint16
	valUint32  *uint32
	valUint64  *uint64
	valMap     *map[string]interface{}
	values     interface{}

	locker locker.Locker
}

func NewStore(l locker.Locker) Store {
	return Store{locker: l}
}

func (s *Store) Reset() {
	s.ensureLocker()
	s.locker.Lock()
	defer s.locker.Unlock()
	s.valBool = nil
	s.valString = nil
	s.valFloat32 = nil
	s.valFloat64 = nil
	s.valInt64 = nil
	s.valInt32 = nil
	s.valInt16 = nil
	s.valInt8 = nil
	s.valInt = nil
	s.valUint = nil
	s.valUint8 = nil
	s.valUint16 = nil
	s.valUint32 = nil
	s.valUint64 = nil
	s.valMap = nil
	s.values = nil
}

func (s *Store) ensureLocker() {
	if s.locker == nil {
		s.locker = locker.NoopLocker{}
	}
}

func (s *Store) RLock() {
	s.ensureLocker()
	s.locker.RLock()
}

func (s *Store) RUnlock() {
	s.ensureLocker()
	s.locker.RUnlock()
}

func (s *Store) Lock() {
	s.ensureLocker()
	s.locker.Lock()
}

func (s *Store) Unlock() {
	s.ensureLocker()
	s.locker.Unlock()
}

func (s *Store) GetBool() *bool                     { return s.valBool }
func (s *Store) SetBool(v *bool)                    { s.valBool = v }
func (s *Store) GetString() *string                 { return s.valString }
func (s *Store) SetString(v *string)                { s.valString = v }
func (s *Store) GetFloat32() *float32               { return s.valFloat32 }
func (s *Store) SetFloat32(v *float32)              { s.valFloat32 = v }
func (s *Store) GetFloat64() *float64               { return s.valFloat64 }
func (s *Store) SetFloat64(v *float64)              { s.valFloat64 = v }
func (s *Store) GetInt64() *int64                   { return s.valInt64 }
func (s *Store) SetInt64(v *int64)                  { s.valInt64 = v }
func (s *Store) GetInt32() *int32                   { return s.valInt32 }
func (s *Store) SetInt32(v *int32)                  { s.valInt32 = v }
func (s *Store) GetInt16() *int16                   { return s.valInt16 }
func (s *Store) SetInt16(v *int16)                  { s.valInt16 = v }
func (s *Store) GetInt8() *int8                     { return s.valInt8 }
func (s *Store) SetInt8(v *int8)                    { s.valInt8 = v }
func (s *Store) GetInt() *int                       { return s.valInt }
func (s *Store) SetInt(v *int)                      { s.valInt = v }
func (s *Store) GetUint() *uint                     { return s.valUint }
func (s *Store) SetUint(v *uint)                    { s.valUint = v }
func (s *Store) GetUint8() *uint8                   { return s.valUint8 }
func (s *Store) SetUint8(v *uint8)                  { s.valUint8 = v }
func (s *Store) GetUint16() *uint16                 { return s.valUint16 }
func (s *Store) SetUint16(v *uint16)                { s.valUint16 = v }
func (s *Store) GetUint32() *uint32                 { return s.valUint32 }
func (s *Store) SetUint32(v *uint32)                { s.valUint32 = v }
func (s *Store) GetUint64() *uint64                 { return s.valUint64 }
func (s *Store) SetUint64(v *uint64)                { s.valUint64 = v }
func (s *Store) GetMap() *map[string]interface{}    { return s.valMap }
func (s *Store) SetMap(v *map[string]interface{})   { s.valMap = v }
func (s *Store) GetValues() interface{}             { return s.values }
func (s *Store) SetValues(v interface{})            { s.values = v }
func (s *Store) GetLocker() locker.Locker           { return s.locker }
func (s *Store) SetLocker(l locker.Locker)          { s.locker = l }
