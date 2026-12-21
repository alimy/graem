package tg

func decodeWaveform(data []byte) []uint8 {
	if len(data) == 0 {
		return nil
	}
	count := len(data) * 8 / 5
	out := make([]uint8, 0, count)
	for i := 0; i < count; i++ {
		var value uint8
		for bit := 0; bit < 5; bit++ {
			pos := i*5 + bit
			if pos/8 >= len(data) {
				return out
			}
			value |= (data[pos/8] >> (pos % 8) & 1) << bit
		}
		out = append(out, value)
	}
	return out
}
