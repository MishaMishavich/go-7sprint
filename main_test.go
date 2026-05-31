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

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		count   int
		town    string
		status  int
	}{
		{"/cafe?city=moscow&count=", 0, "moscow", http.StatusOK},
		{"/cafe?city=moscow&count=", 1, "moscow", http.StatusOK},
		{"/cafe?city=tula&count=", 2, "tula", http.StatusOK},
		{"/cafe?city=tula&count=", 100, "tula", http.StatusOK},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		request := v.request + strconv.Itoa(v.count)
		req := httptest.NewRequest("GET", request, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, v.status, response.Code)

		numberOfTowns := len(cafeList[v.town])

		slice := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		if len(response.Body.String()) == 0 {
			assert.Equal(t, v.count, 0)
			continue
		}

		if v.count > numberOfTowns {
			assert.Equal(t, numberOfTowns, len(slice))
			continue
		}
		assert.Equal(t, v.count, len(slice))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request   string
		search    string
		wantCount int
		status    int
	}{
		{"/cafe?city=moscow&search=", "фасоль", 0, http.StatusOK},
		{"/cafe?city=moscow&search=", "кофе", 2, http.StatusOK},
		{"/cafe?city=moscow&search=", "вилка", 1, http.StatusOK},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		request := v.request + v.search
		req := httptest.NewRequest("GET", request, nil)
		handler.ServeHTTP(response, req)

		require.Equal(t, v.status, response.Code)

		responseToLower := strings.ToLower(response.Body.String())

		slice := strings.Split(strings.TrimSpace(responseToLower), ",")

		if len(response.Body.String()) == 0 {
			assert.Equal(t, v.wantCount, 0)
			continue
		}
		isContains := false
		counter := 0
		for _, s := range slice {
			if strings.Contains(s, v.search) {
				counter++
			}
		}
		if len(slice) == counter {
			isContains = true
		}
		assert.True(t, isContains)
		assert.Equal(t, v.wantCount, len(slice))
	}
}
