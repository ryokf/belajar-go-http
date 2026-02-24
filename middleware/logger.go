package middleware

import (
	"fmt"
	"net/http"
	"time"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request){
		waktuMulai := time.Now()
		fmt.Printf("[LOG] %s - Method: %s, URL: %s\n", waktuMulai.Format("15:04:05"), r.Method, r.URL.Path)

		// 2. Teruskan request ke handler utama (Ini persis seperti fungsi next() di Express)
		next.ServeHTTP(w, r)

		// 3. (Opsional) Lakukan sesuatu SETELAH handler utama selesai
		durasi := time.Since(waktuMulai)
		fmt.Printf("[LOG] Selesai diproses dalam %v\n", durasi)
	})
}