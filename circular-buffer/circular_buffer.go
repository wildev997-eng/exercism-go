package circularbuffer

import "errors"

// Implement a circular buffer of bytes supporting both overflow-checked writes
// and unconditional, possibly overwriting, writes.
//
// We chose the provided API so that Buffer implements io.ByteReader
// and io.ByteWriter and can be used (size permitting) as a drop in
// replacement for anything using that interface.

// Define the Buffer type here.
type Buffer struct {
	data     []byte
	readPos  int
	writePos int
	count    int
}

func NewBuffer(size int) *Buffer {
	return &Buffer{
		data: make([]byte, size),
	}
}

func (b *Buffer) ReadByte() (byte, error) {
	if b.count == 0 {
		return 0, errors.New("There's nothing to read")
	}

	// Retrieve the byte at readPos.
	bytes := b.data[b.readPos]

	// Advance readPos.
	b.readPos = (b.readPos + 1) % len(b.data)

	// Decrease count.
	b.count--

	// Return the byte and nil error.
	return bytes, nil
}

func (b *Buffer) WriteByte(c byte) error {
	if b.count == len(b.data) {
		return errors.New("There's no free slots left")
	}

	b.data[b.writePos] = c

	b.writePos = (b.writePos + 1) % len(b.data)

	b.count++

	return nil
}

func (b *Buffer) Overwrite(c byte) {
	if b.count < len(b.data) {
		b.WriteByte(c)
		return
	}

	if len(b.data) == 0 {
		return
	}

	b.data[b.writePos] = c

	b.writePos = (b.writePos + 1) % len(b.data)
	b.readPos = (b.readPos + 1) % len(b.data)
}

func (b *Buffer) Reset() {
	b.readPos = 0
	b.writePos = 0
	b.count = 0
}
