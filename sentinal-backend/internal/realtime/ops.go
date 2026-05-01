package realtime

type Operation struct {
	Type string `json:"type"`
	Pos  int    `json:"pos"`
	Text string `json:"text,omitempty"`
	Len  int    `json:"len,omitempty"`
}

func ApplyOperation(content string, op Operation) string {
	switch op.Type {
	case "insert":
		if op.Pos > len(content) {
			op.Pos = len(content)
		}
		return content[:op.Pos] + op.Text + content[op.Pos:]

	case "delete":
		if op.Pos+op.Len > len(content) {
			op.Len = len(content) - op.Pos
		}
		return content[:op.Pos] + content[op.Pos+op.Len:]
	}

	return content

}

func Transform(op Operation, history []Operation) Operation {
	for _, prev := range history {

		// insert vs insert
		if prev.Type == "insert" && op.Type == "insert" {
			if prev.Pos <= op.Pos {
				op.Pos += len(prev.Text)
			}
		}

		// insert vs delete
		if prev.Type == "delete" && op.Type == "insert" {
			if prev.Pos < op.Pos {
				op.Pos -= min(prev.Len, op.Pos-prev.Pos)
			}
		}

		// delete vs insert
		if prev.Type == "insert" && op.Type == "delete" {
			if prev.Pos < op.Pos {
				op.Pos += len(prev.Text)
			}
		}

		// delete vs delete
		if prev.Type == "delete" && op.Type == "delete" {
			if prev.Pos < op.Pos {
				op.Pos -= min(prev.Len, op.Pos-prev.Pos)
			}
		}
	}
	return op
}
