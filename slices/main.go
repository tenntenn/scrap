package main

import (
	"fmt"
	"slices"
)

func main() {
	// Sort: スライスをソート
	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	slices.Sort(nums)
	fmt.Println("Sort:", nums) // [1 1 2 3 4 5 6 9]

	// BinarySearch: ソート済みスライスで二分探索
	idx, found := slices.BinarySearch(nums, 5)
	fmt.Printf("BinarySearch(5): index=%d, found=%v\n", idx, found)

	// Contains: 要素が含まれているか確認
	fmt.Println("Contains(4):", slices.Contains(nums, 4))   // true
	fmt.Println("Contains(10):", slices.Contains(nums, 10)) // false

	// Index: 要素のインデックスを取得
	fmt.Println("Index(9):", slices.Index(nums, 9)) // 7

	// Max, Min: 最大値・最小値を取得
	fmt.Println("Max:", slices.Max(nums)) // 9
	fmt.Println("Min:", slices.Min(nums)) // 1

	// Reverse: スライスを反転
	reversed := slices.Clone(nums)
	slices.Reverse(reversed)
	fmt.Println("Reverse:", reversed) // [9 6 5 4 3 2 1 1]

	// Clone: スライスをクローン
	cloned := slices.Clone(nums)
	fmt.Println("Clone:", cloned)

	// Equal: 2つのスライスが等しいか確認
	fmt.Println("Equal(nums, cloned):", slices.Equal(nums, cloned)) // true

	// Compact: 連続する重複要素を削除
	duplicates := []int{1, 1, 2, 2, 2, 3, 3, 4}
	compacted := slices.Compact(duplicates)
	fmt.Println("Compact:", compacted) // [1 2 3 4]

	// Delete: 指定範囲の要素を削除
	toDelete := []int{0, 1, 2, 3, 4, 5}
	deleted := slices.Delete(toDelete, 2, 4) // index 2から4の手前まで削除
	fmt.Println("Delete(2,4):", deleted)     // [0 1 4 5]

	// Insert: 指定位置に要素を挿入
	toInsert := []int{1, 2, 5, 6}
	inserted := slices.Insert(toInsert, 2, 3, 4) // index 2に3,4を挿入
	fmt.Println("Insert:", inserted)             // [1 2 3 4 5 6]

	// Replace: 指定範囲を新しい要素で置換
	toReplace := []int{1, 2, 3, 4, 5}
	replaced := slices.Replace(toReplace, 1, 4, 10, 20) // index 1-3を10,20で置換
	fmt.Println("Replace:", replaced)                   // [1 10 20 5]
}
