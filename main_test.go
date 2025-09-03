package main

import (
	"fmt"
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

	baseURL := "http://localhost:8080/cafe"
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList["moscow"])},
	}

	cities := []string{"moscow", "tula"}

	for _, city := range cities {
		for _, r := range requests {
			url := fmt.Sprintf("%s?city=%s&count=%d", baseURL, city, r.count)

			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "status code for %s", url)

			bodyBytes := response.Body.Bytes()
			bodyStr := string(bodyBytes)
			cafes := strings.Split(bodyStr, ",")

			var cafesCount int
			for _, c := range cafes {
				if strings.TrimSpace(c) != "" {
					cafesCount++
				}
			}

			expected := r.want
			if r.count > len(cafeList[city]) {
				expected = len(cafeList[city])
			}

			assert.Equal(t, expected, cafesCount, "incorrect number of cafes for the city: %s, count=%d", city, r.count)
		}
	}
}

func TestCafeSearch(t *testing.T) {
	baseURL := "http://localhost:8080/cafe"
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, reqCase := range requests {
		url := fmt.Sprintf("%s?city=moscow&search=%s", baseURL, reqCase.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code, "status code for search: %s", reqCase.search)

		bodyBytes := response.Body.Bytes()
		bodyStr := string(bodyBytes)
		cafes := strings.Split(bodyStr, ",")

		searchUpper := strings.ToUpper(reqCase.search)
		for _, cafe := range cafes {
			cafeName := strings.TrimSpace(cafe)
			if cafeName == "" {
				continue
			}
			cafeNameUpper := strings.ToUpper(cafeName)
			assert.Contains(t, cafeNameUpper, searchUpper, fmt.Sprintf("cafe %s doesn't containt %s", cafeName, reqCase.search))
		}

		actualCount := 0
		for _, c := range cafes {
			if strings.TrimSpace(c) != "" {
				actualCount++
			}
		}
		assert.Equal(t, reqCase.wantCount, actualCount, "incorrect number of cafes for search: %s", reqCase.search)
	}
}
