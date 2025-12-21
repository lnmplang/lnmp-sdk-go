// Package binary provides binary encoding/decoding for LNMP v0.4
//
// This file implements the binary protocol format.
package codec

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"sort"

	"github.com/lnmplang/lnmp-sdk-go/core"
)

// Binary format version
const (
	BinaryVersion byte = 0x04
	BinaryMagic   byte = 0x4C // 'L' for LNMP
)

// Type tags for binary encoding
const (
	TypeTagInt         byte = 0x01
	TypeTagFloat       byte = 0x02
	TypeTagBool        byte = 0x03
	TypeTagString      byte = 0x04
	TypeTagStringArray byte = 0x05
	TypeTagIntArray    byte = 0x06
	TypeTagFloatArray  byte = 0x07
	TypeTagBoolArray   byte = 0x08
	TypeTagNested      byte = 0x09
	TypeTagNull        byte = 0x00
)

// BinaryError represents binary encoding/decoding errors
type BinaryError struct {
	Message string
}

func (e *BinaryError) Error() string {
	return e.Message
}

// Common errors
var (
	ErrInvalidMagic   = &BinaryError{"invalid magic byte"}
	ErrInvalidVersion = &BinaryError{"unsupported version"}
	ErrInvalidTypeTag = &BinaryError{"invalid type tag"}
	ErrUnexpectedEOF  = &BinaryError{"unexpected end of data"}
	ErrInvalidVarInt  = &BinaryError{"invalid varint encoding"}
)

// BinaryEncoder encodes records to binary format
type BinaryEncoder struct {
	SortFields bool
}

// NewBinaryEncoder creates a new binary encoder
func NewBinaryEncoder() *BinaryEncoder {
	return &BinaryEncoder{SortFields: true}
}

// Encode encodes a record to binary format
func (e *BinaryEncoder) Encode(record *core.Record) ([]byte, error) {
	if record == nil || len(record.Fields) == 0 {
		return []byte{BinaryMagic, BinaryVersion, 0}, nil
	}

	var buf bytes.Buffer

	// Write header
	buf.WriteByte(BinaryMagic)
	buf.WriteByte(BinaryVersion)

	// Get fields, optionally sorted
	fields := record.Fields
	if e.SortFields {
		fields = make([]core.Field, len(record.Fields))
		copy(fields, record.Fields)
		sort.Slice(fields, func(i, j int) bool {
			return fields[i].FID < fields[j].FID
		})
	}

	// Write field count as varint
	writeVarInt(&buf, uint64(len(fields)))

	// Write each field
	for _, field := range fields {
		if err := e.encodeField(&buf, &field); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

func (e *BinaryEncoder) encodeField(buf *bytes.Buffer, field *core.Field) error {
	// Write FID (2 bytes, little-endian)
	_ = binary.Write(buf, binary.LittleEndian, field.FID)

	// Write type tag and value
	return e.encodeValue(buf, &field.Value)
}

func (e *BinaryEncoder) encodeValue(buf *bytes.Buffer, value *core.Value) error {
	switch value.Type {
	case core.TypeNull:
		buf.WriteByte(TypeTagNull)

	case core.TypeInt:
		buf.WriteByte(TypeTagInt)
		if i, ok := value.AsInt(); ok {
			writeVarInt(buf, zigzagEncode(i))
		}

	case core.TypeFloat:
		buf.WriteByte(TypeTagFloat)
		if f, ok := value.AsFloat(); ok {
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], floatToUint64(f))
			buf.Write(b[:])
		}

	case core.TypeBool:
		buf.WriteByte(TypeTagBool)
		if b, ok := value.AsBool(); ok {
			if b {
				buf.WriteByte(0x01)
			} else {
				buf.WriteByte(0x00)
			}
		}

	case core.TypeString:
		buf.WriteByte(TypeTagString)
		if s, ok := value.AsString(); ok {
			writeVarInt(buf, uint64(len(s)))
			buf.WriteString(s)
		}

	case core.TypeArray:
		buf.WriteByte(TypeTagStringArray)
		if arr, ok := value.AsArray(); ok {
			writeVarInt(buf, uint64(len(arr)))
			for _, s := range arr {
				writeVarInt(buf, uint64(len(s)))
				buf.WriteString(s)
			}
		}

	case core.TypeIntArray:
		buf.WriteByte(TypeTagIntArray)
		if arr, ok := value.Data.([]int64); ok {
			writeVarInt(buf, uint64(len(arr)))
			for _, i := range arr {
				writeVarInt(buf, zigzagEncode(i))
			}
		}

	case core.TypeFloatArray:
		buf.WriteByte(TypeTagFloatArray)
		if arr, ok := value.Data.([]float64); ok {
			writeVarInt(buf, uint64(len(arr)))
			for _, f := range arr {
				var b [8]byte
				binary.LittleEndian.PutUint64(b[:], floatToUint64(f))
				buf.Write(b[:])
			}
		}

	case core.TypeNested:
		buf.WriteByte(TypeTagNested)
		if nested, ok := value.AsNested(); ok {
			nestedBytes, err := e.Encode(nested)
			if err != nil {
				return err
			}
			// Skip the magic and version for nested (just write count+fields)
			if len(nestedBytes) > 2 {
				buf.Write(nestedBytes[2:])
			} else {
				writeVarInt(buf, 0)
			}
		}

	default:
		return &BinaryError{"unsupported value type"}
	}

	return nil
}

// BinaryDecoder decodes binary format to records
type BinaryDecoder struct {
	Strict bool
}

// NewBinaryDecoder creates a new binary decoder
func NewBinaryDecoder() *BinaryDecoder {
	return &BinaryDecoder{Strict: false}
}

// Decode decodes binary data to a record
func (d *BinaryDecoder) Decode(data []byte) (*core.Record, error) {
	if len(data) < 3 {
		return nil, ErrUnexpectedEOF
	}

	buf := bytes.NewReader(data)

	// Read and validate magic
	magic, err := buf.ReadByte()
	if err != nil {
		return nil, ErrUnexpectedEOF
	}
	if magic != BinaryMagic {
		return nil, ErrInvalidMagic
	}

	// Read and validate version
	version, err := buf.ReadByte()
	if err != nil {
		return nil, ErrUnexpectedEOF
	}
	if version != BinaryVersion {
		return nil, ErrInvalidVersion
	}

	// Read field count
	fieldCount, err := readVarInt(buf)
	if err != nil {
		return nil, err
	}

	record := core.NewRecord()
	lastFID := core.Fid(0)

	for i := uint64(0); i < fieldCount; i++ {
		field, err := d.decodeField(buf)
		if err != nil {
			return nil, err
		}

		// Validate ordering in strict mode
		if d.Strict && field.FID <= lastFID && i > 0 {
			return nil, &BinaryError{"fields not in canonical order"}
		}
		lastFID = field.FID

		record.Add(field.FID, field.Value)
	}

	return record, nil
}

func (d *BinaryDecoder) decodeField(buf *bytes.Reader) (*core.Field, error) {
	// Read FID (2 bytes, little-endian)
	var fid uint16
	if err := binary.Read(buf, binary.LittleEndian, &fid); err != nil {
		return nil, ErrUnexpectedEOF
	}

	// Decode value
	value, err := d.decodeValue(buf)
	if err != nil {
		return nil, err
	}

	return &core.Field{FID: core.Fid(fid), Value: *value}, nil
}

func (d *BinaryDecoder) decodeValue(buf *bytes.Reader) (*core.Value, error) {
	typeTag, err := buf.ReadByte()
	if err != nil {
		return nil, ErrUnexpectedEOF
	}

	switch typeTag {
	case TypeTagNull:
		v := core.NewNullValue()
		return &v, nil

	case TypeTagInt:
		raw, err := readVarInt(buf)
		if err != nil {
			return nil, err
		}
		i := zigzagDecode(raw)
		v := core.NewIntValue(i)
		return &v, nil

	case TypeTagFloat:
		var b [8]byte
		if _, err := io.ReadFull(buf, b[:]); err != nil {
			return nil, ErrUnexpectedEOF
		}
		f := uint64ToFloat(binary.LittleEndian.Uint64(b[:]))
		v := core.NewFloatValue(f)
		return &v, nil

	case TypeTagBool:
		b, err := buf.ReadByte()
		if err != nil {
			return nil, ErrUnexpectedEOF
		}
		v := core.NewBoolValue(b != 0)
		return &v, nil

	case TypeTagString:
		length, err := readVarInt(buf)
		if err != nil {
			return nil, err
		}
		str := make([]byte, length)
		if _, err := io.ReadFull(buf, str); err != nil {
			return nil, ErrUnexpectedEOF
		}
		v := core.NewStringValue(string(str))
		return &v, nil

	case TypeTagStringArray:
		count, err := readVarInt(buf)
		if err != nil {
			return nil, err
		}
		arr := make([]string, count)
		for i := uint64(0); i < count; i++ {
			length, err := readVarInt(buf)
			if err != nil {
				return nil, err
			}
			str := make([]byte, length)
			if _, err := io.ReadFull(buf, str); err != nil {
				return nil, ErrUnexpectedEOF
			}
			arr[i] = string(str)
		}
		v := core.NewArrayValue(arr)
		return &v, nil

	case TypeTagIntArray:
		count, err := readVarInt(buf)
		if err != nil {
			return nil, err
		}
		arr := make([]int64, count)
		for i := uint64(0); i < count; i++ {
			raw, err := readVarInt(buf)
			if err != nil {
				return nil, err
			}
			arr[i] = zigzagDecode(raw)
		}
		v := core.NewIntArrayValue(arr)
		return &v, nil

	case TypeTagFloatArray:
		count, err := readVarInt(buf)
		if err != nil {
			return nil, err
		}
		arr := make([]float64, count)
		for i := uint64(0); i < count; i++ {
			var b [8]byte
			if _, err := io.ReadFull(buf, b[:]); err != nil {
				return nil, ErrUnexpectedEOF
			}
			arr[i] = uint64ToFloat(binary.LittleEndian.Uint64(b[:]))
		}
		v := core.NewFloatArrayValue(arr)
		return &v, nil

	default:
		return nil, ErrInvalidTypeTag
	}
}

// --- VarInt encoding/decoding ---

func writeVarInt(buf *bytes.Buffer, value uint64) {
	for value >= 0x80 {
		buf.WriteByte(byte(value) | 0x80)
		value >>= 7
	}
	buf.WriteByte(byte(value))
}

func readVarInt(buf *bytes.Reader) (uint64, error) {
	var result uint64
	var shift uint
	for {
		b, err := buf.ReadByte()
		if err != nil {
			return 0, ErrUnexpectedEOF
		}
		result |= uint64(b&0x7F) << shift
		if b&0x80 == 0 {
			break
		}
		shift += 7
		if shift > 63 {
			return 0, ErrInvalidVarInt
		}
	}
	return result, nil
}

// --- ZigZag encoding for signed integers ---

func zigzagEncode(i int64) uint64 {
	return uint64((i << 1) ^ (i >> 63))
}

func zigzagDecode(u uint64) int64 {
	return int64(u>>1) ^ -int64(u&1)
}

// --- Float conversion ---

func floatToUint64(f float64) uint64 {
	return math.Float64bits(f)
}

func uint64ToFloat(u uint64) float64 {
	return math.Float64frombits(u)
}

// EncodeRecordToBinary converts record to binary format
func EncodeRecordToBinary(record *core.Record) ([]byte, error) {
	enc := NewBinaryEncoder()
	return enc.Encode(record)
}

// DecodeRecordFromBinary converts binary data to record
func DecodeRecordFromBinary(data []byte) (*core.Record, error) {
	dec := NewBinaryDecoder()
	return dec.Decode(data)
}
