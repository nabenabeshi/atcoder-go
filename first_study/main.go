// abc_XXXX_a/main.go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// 標準入力を読み込むためのスキャナーを準備
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords) // スペース区切りで単語を読み込む設定

	// N個の整数を読み込む
	scanner.Scan()
	nStr := scanner.Text()
	var n int
	fmt.Sscan(nStr, &n)

	sum := 0
	for i := 0; i < n; i++ {

		// 次を読み込む
		scanner.Scan()
		aStr := scanner.Text()
		var a int
		fmt.Sscan(aStr, &a)
		sum += a
	}

	fmt.Println(sum)

}
