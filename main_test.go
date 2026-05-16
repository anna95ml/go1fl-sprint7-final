package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

// TestCafeCount() — проверяет работу сервера при разных значениях параметра count;
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])}, //"/cafe?city=moscow&search=ложка"
	}
	for _, v := range requests {
		request := "/cafe?city=moscow&count=" + strconv.Itoa(v.count)

		// создаем рекордер и запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)
		// вызываем обработчик
		handler.ServeHTTP(response, req)
		// проверяем, что запрос успешно обработан
		require.Equal(t, http.StatusOK, response.Code, "handler status not ok")

		result := strings.TrimSpace(response.Body.String())
		//fmt.Println("req:", request)
		//fmt.Println("response:", response)
		//fmt.Println("result:", result)
		var res int
		if result != "" {
			res = len(strings.Split(result, ","))
		}
		//fmt.Println("res:", res)
		//fmt.Println("want", v.want)
		assert.Equal(t, v.want, res, "res: %d, want: %d", res, v.want)
	}
}

// TestCafeSearch() — проверяет результат поиска кафе по указанной подстроке в параметре search.
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"КОФЕ", 2},
		{"", len(cafeList["moscow"])},
	}
	for _, v := range requests {
		request := "/cafe?city=moscow&search=" + v.search

		// создаем рекордер и запрос
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)
		// вызываем обработчик
		handler.ServeHTTP(response, req)
		// проверяем, что запрос успешно обработан
		require.Equal(t, http.StatusOK, response.Code, "handler status not ok")

		result := strings.TrimSpace(response.Body.String())
		//fmt.Println("req:", request)
		//fmt.Println("response:", response)
		//fmt.Println("result:", result)
		var cafesCount int
		var cafes []string
		if result != "" {
			cafes = strings.Split(result, ",")
			cafesCount = len(cafes)
		}
		//fmt.Println("res:", res)
		//fmt.Println("want", v.want)
		assert.Equal(t, v.wantCount, cafesCount, "case: %q, res: %d, want: %d", v.search, cafesCount, v.wantCount)
		searchLower := strings.ToLower(v.search)
		for _, c := range cafes {
			assert.True(t, strings.Contains(strings.ToLower(c), searchLower), "кафе %q не содержит строку %q", c, v.search)
		}
	}
}
