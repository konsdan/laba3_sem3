// rbtree.go
package ds

import (
	"errors"
	"fmt"
	"strings"
)

type rbColor uint8

const (
	rbRed rbColor = iota
	rbBlack
)

type rbNode[T any] struct {
	data   T
	color  rbColor
	left   *rbNode[T]
	right  *rbNode[T]
	parent *rbNode[T]
}

type RBtree[T any] struct {
	nil_  *rbNode[T]
	root  *rbNode[T]
	count int
	less  func(a, b T) bool
}

func NewRBtree[T any](less func(a, b T) bool) *RBtree[T] {
	t := &RBtree[T]{less: less}
	t.initNil()
	return t
}

func (t *RBtree[T]) initNil() {
	t.nil_ = &rbNode[T]{color: rbBlack}
	t.nil_.left = t.nil_
	t.nil_.right = t.nil_
	t.nil_.parent = t.nil_
	t.root = t.nil_
}

func (t *RBtree[T]) leftRotate(x *rbNode[T]) {
	y := x.right
	x.right = y.left
	if y.left != t.nil_ {
		y.left.parent = x
	}
	y.parent = x.parent
	if x.parent == t.nil_ {
		t.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}
	y.left = x
	x.parent = y
}

func (t *RBtree[T]) rightRotate(x *rbNode[T]) {
	y := x.left
	x.left = y.right
	if y.right != t.nil_ {
		y.right.parent = x
	}
	y.parent = x.parent
	if x.parent == t.nil_ {
		t.root = y
	} else if x == x.parent.right {
		x.parent.right = y
	} else {
		x.parent.left = y
	}
	y.right = x
	x.parent = y
}

func (t *RBtree[T]) insertFixup(z *rbNode[T]) {
	for z.parent.color == rbRed {
		if z.parent == z.parent.parent.left {
			y := z.parent.parent.right
			if y.color == rbRed {
				z.parent.color = rbBlack
				y.color = rbBlack
				z.parent.parent.color = rbRed
				z = z.parent.parent
			} else {
				if z == z.parent.right {
					z = z.parent
					t.leftRotate(z)
				}
				z.parent.color = rbBlack
				z.parent.parent.color = rbRed
				t.rightRotate(z.parent.parent)
			}
		} else {
			y := z.parent.parent.left
			if y.color == rbRed {
				z.parent.color = rbBlack
				y.color = rbBlack
				z.parent.parent.color = rbRed
				z = z.parent.parent
			} else {
				if z == z.parent.left {
					z = z.parent
					t.rightRotate(z)
				}
				z.parent.color = rbBlack
				z.parent.parent.color = rbRed
				t.leftRotate(z.parent.parent)
			}
		}
	}
	t.root.color = rbBlack
}

func (t *RBtree[T]) transplant(u, v *rbNode[T]) {
	if u.parent == t.nil_ {
		t.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}
	v.parent = u.parent
}

func (t *RBtree[T]) treeMinimum(x *rbNode[T]) *rbNode[T] {
	for x.left != t.nil_ {
		x = x.left
	}
	return x
}

func (t *RBtree[T]) deleteFixup(x *rbNode[T]) {
	for x != t.root && x.color == rbBlack {
		if x == x.parent.left {
			w := x.parent.right
			if w.color == rbRed {
				w.color = rbBlack
				x.parent.color = rbRed
				t.leftRotate(x.parent)
				w = x.parent.right
			}
			if w.left.color == rbBlack && w.right.color == rbBlack {
				w.color = rbRed
				x = x.parent
			} else {
				if w.right.color == rbBlack {
					w.left.color = rbBlack
					w.color = rbRed
					t.rightRotate(w)
					w = x.parent.right
				}
				w.color = x.parent.color
				x.parent.color = rbBlack
				w.right.color = rbBlack
				t.leftRotate(x.parent)
				x = t.root
			}
		} else {
			w := x.parent.left
			if w.color == rbRed {
				w.color = rbBlack
				x.parent.color = rbRed
				t.rightRotate(x.parent)
				w = x.parent.left
			}
			if w.right.color == rbBlack && w.left.color == rbBlack {
				w.color = rbRed
				x = x.parent
			} else {
				if w.left.color == rbBlack {
					w.right.color = rbBlack
					w.color = rbRed
					t.leftRotate(w)
					w = x.parent.left
				}
				w.color = x.parent.color
				x.parent.color = rbBlack
				w.left.color = rbBlack
				t.rightRotate(x.parent)
				x = t.root
			}
		}
	}
	x.color = rbBlack
}

func (t *RBtree[T]) treeSearch(x *rbNode[T], key T) *rbNode[T] {
	for x != t.nil_ && !eq(key, x.data) {
		if t.less(key, x.data) {
			x = x.left
		} else {
			x = x.right
		}
	}
	return x
}

func (t *RBtree[T]) destroyTree(x *rbNode[T]) {
	if x == t.nil_ {
		return
	}
	stack := []*rbNode[T]{x}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.left != t.nil_ {
			stack = append(stack, cur.left)
		}
		if cur.right != t.nil_ {
			stack = append(stack, cur.right)
		}
	}
}

func (t *RBtree[T]) Insert(v T) {
	z := &rbNode[T]{data: v, color: rbRed, left: t.nil_, right: t.nil_, parent: t.nil_}
	y := t.nil_
	x := t.root
	for x != t.nil_ {
		y = x
		if t.less(z.data, x.data) {
			x = x.left
		} else {
			x = x.right
		}
	}
	z.parent = y
	if y == t.nil_ {
		t.root = z
	} else if t.less(z.data, y.data) {
		y.left = z
	} else {
		y.right = z
	}
	t.insertFixup(z)
	t.count++
}

func (t *RBtree[T]) Remove(key T) bool {
	z := t.treeSearch(t.root, key)
	if z == t.nil_ {
		return false
	}
	y := z
	yOrigColor := y.color
	var x *rbNode[T]
	if z.left == t.nil_ {
		x = z.right
		t.transplant(z, z.right)
	} else if z.right == t.nil_ {
		x = z.left
		t.transplant(z, z.left)
	} else {
		y = t.treeMinimum(z.right)
		yOrigColor = y.color
		x = y.right
		if y != z.right {
			t.transplant(y, y.right)
			y.right = z.right
			y.right.parent = y
		} else {
			x.parent = y
		}
		t.transplant(z, y)
		y.left = z.left
		y.left.parent = y
		y.color = z.color
	}
	if yOrigColor == rbBlack {
		t.deleteFixup(x)
	}
	t.count--
	return true
}

func (t *RBtree[T]) Contains(key T) bool { return t.treeSearch(t.root, key) != t.nil_ }
func (t *RBtree[T]) IsEmpty() bool       { return t.root == t.nil_ }
func (t *RBtree[T]) Size() int           { return t.count }

func (t *RBtree[T]) collectInOrderImpl(x *rbNode[T], out *DynamicArray[T]) {
	if x == t.nil_ {
		return
	}
	t.collectInOrderImpl(x.left, out)
	out.PushBack(x.data)
	t.collectInOrderImpl(x.right, out)
}

func (t *RBtree[T]) CollectInOrder(out *DynamicArray[T]) { t.collectInOrderImpl(t.root, out) }

func (t *RBtree[T]) collectPreOrderImpl(x *rbNode[T], out *DynamicArray[T]) {
	if x == t.nil_ {
		return
	}
	out.PushBack(x.data)
	t.collectPreOrderImpl(x.left, out)
	t.collectPreOrderImpl(x.right, out)
}

func (t *RBtree[T]) CollectPreOrder(out *DynamicArray[T]) { t.collectPreOrderImpl(t.root, out) }

func (t *RBtree[T]) Println() {
	out := &DynamicArray[T]{}
	t.CollectInOrder(out)
	var sb strings.Builder
	sb.WriteString("[")
	for i := 0; i < out.Size(); i++ {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(fmt.Sprint(out.Get(i)))
	}
	sb.WriteString("]\n")
	fmt.Print(sb.String())
}

func (t *RBtree[T]) serializeNode(x *rbNode[T], sb *strings.Builder) {
	if x == t.nil_ {
		sb.WriteString("(#)")
		return
	}
	col := "B "
	if x.color == rbRed {
		col = "R "
	}
	sb.WriteString("(")
	sb.WriteString(col)
	sb.WriteString(fmt.Sprint(x.data))
	sb.WriteString(" ")
	t.serializeNode(x.left, sb)
	sb.WriteString(" ")
	t.serializeNode(x.right, sb)
	sb.WriteString(")")
}

func (t *RBtree[T]) deserializeNode(s string, pos *int) (*rbNode[T], error) {
	skipSpaces := func() {
		for *pos < len(s) && s[*pos] == ' ' {
			*pos++
		}
	}
	skipSpaces()
	if *pos >= len(s) || s[*pos] != '(' {
		return nil, fmt.Errorf("expected '(' at %d", *pos)
	}
	*pos++
	skipSpaces()
	if *pos < len(s) && s[*pos] == '#' {
		*pos++
		skipSpaces()
		if *pos < len(s) && s[*pos] == ')' {
			*pos++
		}
		return t.nil_, nil
	}
	color := rbBlack
	if *pos < len(s) && s[*pos] == 'R' {
		color = rbRed
	}
	*pos++
	skipSpaces()
	start := *pos
	for *pos < len(s) && s[*pos] != ' ' && s[*pos] != '(' && s[*pos] != ')' {
		*pos++
	}
	var value T
	if _, err := fmt.Sscan(s[start:*pos], &value); err != nil {
		return nil, err
	}
	left, err := t.deserializeNode(s, pos)
	if err != nil {
		return nil, err
	}
	right, err := t.deserializeNode(s, pos)
	if err != nil {
		return nil, err
	}
	skipSpaces()
	if *pos < len(s) && s[*pos] == ')' {
		*pos++
	}
	n := &rbNode[T]{data: value, color: color, left: left, right: right, parent: t.nil_}
	if left != t.nil_ {
		left.parent = n
	}
	if right != t.nil_ {
		right.parent = n
	}
	t.count++
	return n, nil
}

func (t *RBtree[T]) SerializeText() string {
	var sb strings.Builder
	t.serializeNode(t.root, &sb)
	return sb.String()
}

func (t *RBtree[T]) SerializeBinary() []byte {
	out := make([]byte, 8)
	writeU64(out, uint64(t.count))
	var rec func(x *rbNode[T])
	rec = func(x *rbNode[T]) {
		if x == t.nil_ {
			out = append(out, 0)
			return
		}
		if x.color == rbRed {
			out = append(out, 1)
		} else {
			out = append(out, 2)
		}
		WriteValue(&out, x.data)
		rec(x.left)
		rec(x.right)
	}
	rec(t.root)
	return out
}

func (t *RBtree[T]) destroy() {
	// В Go сборка мусора всё сделает; явный обход не обязателен.
	t.root = t.nil_
	t.count = 0
}

// helpers
func writeU64(buf []byte, v uint64) {
	binary := [8]byte{}
	_ = binary
	// используем encoding/binary
	putU64(buf, v)
}

func putU64(buf []byte, v uint64) {
	// локальный маленький хелпер
	buf[0] = byte(v)
	buf[1] = byte(v >> 8)
	buf[2] = byte(v >> 16)
	buf[3] = byte(v >> 24)
	buf[4] = byte(v >> 32)
	buf[5] = byte(v >> 40)
	buf[6] = byte(v >> 48)
	buf[7] = byte(v >> 56)
}

func readU64(data []byte) uint64 {
	return uint64(data[0]) | uint64(data[1])<<8 | uint64(data[2])<<16 | uint64(data[3])<<24 |
		uint64(data[4])<<32 | uint64(data[5])<<40 | uint64(data[6])<<48 | uint64(data[7])<<56
}

func eq(a, b interface{}) bool {
	// для comparable-типов работает ==; для прочих — reflect
	return fmt.Sprint(a) == fmt.Sprint(b)
}

func DeserializeRBtreeTextInt(s string) (*RBtree[int], error) {
	t := NewRBtree[int](func(a, b int) bool { return a < b })
	var pos int
	root, err := t.deserializeNode(s, &pos)
	if err != nil {
		return nil, err
	}
	t.root = root
	if t.root != t.nil_ {
		t.root.parent = t.nil_
	}
	return t, nil
}

func DeserializeRBtreeBinaryInt(data []byte) (*RBtree[int], error) {
	if len(data) < 8 {
		return nil, errors.New("rbtree: too short")
	}
	less := func(a, b int) bool { return a < b }
	t := NewRBtree[int](less)

	n := int(readU64(data))
	pos := 8
	var rec func() (*rbNode[int], error)
	rec = func() (*rbNode[int], error) {
		if pos >= len(data) {
			return nil, errors.New("rbtree: unexpected eof")
		}
		flag := data[pos]
		pos++
		if flag == 0 {
			return t.nil_, nil
		}
		v, err := readI64(data, &pos)
		if err != nil {
			return nil, err
		}
		node := &rbNode[int]{
			data:   int(v), // явное приведение int64 -> int
			color:  rbBlack,
			left:   t.nil_,
			right:  t.nil_,
			parent: t.nil_,
		}
		if flag == 1 {
			node.color = rbRed
		}
		node.left, err = rec()
		if err != nil {
			return nil, err
		}
		node.right, err = rec()
		if err != nil {
			return nil, err
		}
		if node.left != t.nil_ {
			node.left.parent = node
		}
		if node.right != t.nil_ {
			node.right.parent = node
		}
		return node, nil
	}

	root, err := rec()
	if err != nil {
		return nil, err
	}
	t.root = root
	if t.root != t.nil_ {
		t.root.parent = t.nil_
	}
	t.count = n
	return t, nil
}
