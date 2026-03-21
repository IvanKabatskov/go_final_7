package main

import (
	"net/http"
	"net/http/httptest"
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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		URL string
		res int
	}{
		{"/cafe?count=0&city=moscow", 0},
		{"/cafe?count=1&city=moscow", 1},
		{"/cafe?count=2&city=moscow", 2},
		{"/cafe?count=100&city=moscow", min(100, len(cafeList["moscow"]))},
	}

	for _, v := range requests {

		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", v.URL, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		var actualCount int
		body := strings.TrimSpace(response.Body.String())

		if body == "" {
			actualCount = 0
		} else {
			actualCount = len(strings.Split(body, ","))
		}
		assert.Equal(t, v.res, actualCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		URL string
		res int
	}{
		{"/cafe?search=фасоль&city=moscow", 0},
		{"/cafe?search=кофе&city=moscow", 2},
		{"/cafe?search=вилка&city=moscow", 1},
	}
	for _, v := range requests {

		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", v.URL, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		var actualCount int
		var cafes []string

		body := strings.TrimSpace(response.Body.String())

		if body == "" {
			actualCount = 0
		} else {
			cafes = strings.Split(body, ",")
			actualCount = len(cafes)
		}
		assert.Equal(t, v.res, actualCount)

		//Блок проверки наличия искомого слова в названиях кафе
		search := req.FormValue("search")

		for _, cafe := range cafes {

			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(search)))

		}
	}
}
