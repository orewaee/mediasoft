package main

import "fmt"

type ListNode struct {
	Value int
	Next  *ListNode
}

type LinkedList struct {
	Head *ListNode
}

func (l *LinkedList) PushFront(v int) {
	l.Head = &ListNode{Value: v, Next: l.Head}
}

func (l *LinkedList) Print() {
	for cur := l.Head; cur != nil; cur = cur.Next {
		fmt.Print(cur.Value, " ")
	}

	fmt.Println()
}

type QueueNode struct {
	Value int
	Next  *QueueNode
}

type Queue struct {
	Front *QueueNode
	Back  *QueueNode
}

func (q *Queue) Enqueue(v int) {
	n := &QueueNode{Value: v}
	if q.Back != nil {
		q.Back.Next = n
	}

	q.Back = n
	if q.Front == nil {
		q.Front = n
	}
}

func (q *Queue) Dequeue() (int, bool) {
	if q.Front == nil {
		return 0, false
	}

	v := q.Front.Value
	q.Front = q.Front.Next
	if q.Front == nil {
		q.Back = nil
	}

	return v, true
}

func (q *Queue) IsEmpty() bool {
	return q.Front == nil
}

type TreeNode struct {
	Value int
	Left  *TreeNode
	Right *TreeNode
}

type BinaryTree struct {
	Root *TreeNode
}

func (t *BinaryTree) Insert(v int) {
	t.Root = insertNode(t.Root, v)
}

func insertNode(n *TreeNode, v int) *TreeNode {
	if n == nil {
		return &TreeNode{Value: v}
	}

	if v < n.Value {
		n.Left = insertNode(n.Left, v)
	} else {
		n.Right = insertNode(n.Right, v)
	}

	return n
}

func (t *BinaryTree) Search(v int) bool {
	return searchNode(t.Root, v)
}

func searchNode(n *TreeNode, v int) bool {
	if n == nil {
		return false
	}

	if v == n.Value {
		return true
	}

	if v < n.Value {
		return searchNode(n.Left, v)
	}

	return searchNode(n.Right, v)
}

func (t *BinaryTree) Inorder() {
	inorder(t.Root)
	fmt.Println()
}

func inorder(n *TreeNode) {
	if n == nil {
		return
	}

	inorder(n.Left)
	fmt.Print(n.Value, " ")
	inorder(n.Right)
}

func main() {
	fmt.Println("Односвязанный список")
	list := &LinkedList{}
	list.PushFront(3)
	list.PushFront(2)
	list.PushFront(1)
	list.Print()

	fmt.Println("Очередь")
	q := &Queue{}
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	for v, ok := q.Dequeue(); ok; v, ok = q.Dequeue() {
		fmt.Println(v)
	}

	fmt.Println("Бинарное дерево")
	t := &BinaryTree{}
	for _, v := range []int{5, 3, 7, 2, 4, 6, 8} {
		t.Insert(v)
	}

	t.Inorder()
	fmt.Println("Search 4:", t.Search(4))
	fmt.Println("Search 9:", t.Search(9))
}
