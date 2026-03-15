package escpos

import (
	"bytes"
	"fmt"
	"strings"

	"local_printer/internal/model"
)

type Renderer struct{}

func NewRenderer() *Renderer {
	return &Renderer{}
}

func (r *Renderer) Render(req model.LocalPrintRequest, items []model.OrderItem) []byte {
	var b bytes.Buffer
	b.Write([]byte{0x1B, 0x40})

	writeLine(&b, "=== NUEVO PEDIDO ===")
	writeLine(&b, fmt.Sprintf("Mesa: %s", req.Table.Name))
	writeLine(&b, fmt.Sprintf("Orden: %s", req.Order.LocalOrderID))
	writeLine(&b, "---------------------")
	for _, item := range items {
		writeLine(&b, fmt.Sprintf("%dx %s", item.Qty, item.Name))
		if strings.TrimSpace(item.Notes) != "" {
			writeLine(&b, fmt.Sprintf("  Nota item: %s", item.Notes))
		}
	}
	if strings.TrimSpace(req.Order.Notes) != "" {
		writeLine(&b, "---------------------")
		writeLine(&b, fmt.Sprintf("Notas orden: %s", req.Order.Notes))
	}
	writeLine(&b, "")
	writeLine(&b, "")
	b.Write([]byte{0x1D, 0x56, 0x00})
	return b.Bytes()
}

func writeLine(b *bytes.Buffer, line string) {
	b.WriteString(line)
	b.WriteByte('\n')
}
