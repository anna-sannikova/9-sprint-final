package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	t.Run("размер 0", func(t *testing.T) {
		result := generateRandomElements(0)
		if len(result) != 0 {
			t.Errorf("Ожидался пустой слайс, но получен размер %d", len(result))
		}
	})

	t.Run("размер положительный", func(t *testing.T) {
		size := 5
		result := generateRandomElements(size)
		if len(result) != size {
			t.Errorf("Ожидался размер %d, но получен %d", size, len(result))
		}
		for _, v := range result {
			if v < 0 {
				t.Error("Все числа должны быть положительными")
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("пустой слайс", func(t *testing.T) {
		_, err := maximum([]int{})
		if err == nil {
			t.Error("Ожидалась ошибка для пустого слайса")
		}
	})

	t.Run("один элемент", func(t *testing.T) {
		val, err := maximum([]int{42})
		if err != nil {
			t.Error("Не ожидалось ошибки для одного элемента")
		}
		if val != 42 {
			t.Errorf("Ожидалось 42, но получено %d", val)
		}
	})

	t.Run("несколько элементов", func(t *testing.T) {
		val, err := maximum([]int{1, 5, 3, 9, 2})
		if err != nil {
			t.Error("Не ожидалось ошибки")
		}
		if val != 9 {
			t.Errorf("Ожидалось 9, но получено %d", val)
		}
	})

	t.Run("все одинаковые", func(t *testing.T) {
		val, err := maximum([]int{7, 7, 7})
		if err != nil {
			t.Error("Не ожидалось ошибки")
		}
		if val != 7 {
			t.Errorf("Ожидалось 7, но получено %d", val)
		}
	})
}

func TestMaxChunks(t *testing.T) {
	t.Run("пустой слайс", func(t *testing.T) {
		_, err := maxChunks([]int{})
		if err == nil {
			t.Error("Ожидалась ошибка для пустого слайса")
		}
	})

	t.Run("один элемент", func(t *testing.T) {
		val, err := maxChunks([]int{42})
		if err != nil {
			t.Error("Не ожидалось ошибки для одного элемента")
		}
		if val != 42 {
			t.Errorf("Ожидалось 42, но получено %d", val)
		}
	})

	t.Run("несколько элементов", func(t *testing.T) {
		val, err := maxChunks([]int{1, 5, 3, 9, 2})
		if err != nil {
			t.Error("Не ожидалось ошибки")
		}
		if val != 9 {
			t.Errorf("Ожидалось 9, но получено %d", val)
		}
	})

	t.Run("большие данные", func(t *testing.T) {
		data := []int{1, 100, 50, 75, 25, 90, 60, 80, 40, 30}
		val, err := maxChunks(data)
		if err != nil {
			t.Error("Не ожидалось ошибки")
		}
		expected := 100
		if val != expected {
			t.Errorf("Ожидалось %d, но получено %d", expected, val)
		}
	})
}
