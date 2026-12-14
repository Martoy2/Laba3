package structures

import (
	"encoding/binary"
	"errors"
	"io"
	"strings"
)

var (
	errBinaryType = errors.New("Binary: wrong container type")
	errBinaryEOF  = errors.New("Binary: unexpected end of file")
)

// Бинарный формат:
// [тип: 1 байт] [кол-во элементов: 4 байта] затем для каждого элемента [длина: 4 байта] [байты строки]
// Числа пишутся little-endian (младший байт первым).

func SaveBinary(w io.Writer, c Container) error { // O(n)
	// элементы берём из текстовой сериализации: токены через пробел
	tokens := SplitFields(c.Serialize())

	data := []byte{c.Type()}
	data = binary.LittleEndian.AppendUint32(data, uint32(len(tokens)))
	for _, token := range tokens {
		value := UnescapeValue(token)
		data = binary.LittleEndian.AppendUint32(data, uint32(len(value)))
		data = append(data, value...)
	}

	_, err := w.Write(data)
	return err
}

func readNumber(r io.Reader) (uint32, error) { // O(1)
	var buf [4]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return 0, errBinaryEOF
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}

func LoadBinary(r io.Reader, c Container) error { // O(n)
	var t [1]byte
	if _, err := io.ReadFull(r, t[:]); err != nil || t[0] != c.Type() {
		return errBinaryType
	}

	count, err := readNumber(r)
	if err != nil {
		return err
	}

	tokens := make([]string, 0, count)
	for i := uint32(0); i < count; i++ {
		length, err := readNumber(r)
		if err != nil {
			return err
		}

		value := make([]byte, length)
		if _, err := io.ReadFull(r, value); err != nil {
			return errBinaryEOF
		}
		tokens = append(tokens, EscapeValue(string(value)))
	}

	c.Deserialize(strings.Join(tokens, " "))
	return nil
}
