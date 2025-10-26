package main

import "fmt"

func main() {
    // 1. Работа с массивом/срезом (slice)
    fruits := []string{"apple", "banana", "orange"}
    
    // range возвращает два значения:
    // index - индекс текущего элемента
    // value - копия значения элемента
    for index, value := range fruits {
        fmt.Printf("Index: %d, Value: %s\n", index, value)
    }

    // Если нужен только индекс
    for index := range fruits {
        fmt.Printf("Index: %d\n", index)
    }

    // Если нужно только значение (используем _ для пропуска индекса)
    for _, value := range fruits {
        fmt.Printf("Value: %s\n", value)
    }

    // 2. Работа с картой (map)
    capitals := map[string]string{
        "USA": "Washington",
        "Japan": "Tokyo",
    }

    // Для карт range возвращает ключ и значение
    for key, value := range capitals {
        fmt.Printf("Country: %s, Capital: %s\n", key, value)
    }

    // 3. Работа со строками
    str := "Hello"
    // Для строк range возвращает:
    // pos - начальную позицию руны в байтах
    // rune - Unicode кодовая точка
    for pos, char := range str {
        fmt.Printf("Position: %d, Character: %c\n", pos, char)
    }

    // 4. Работа с каналом (channel)
    ch := make(chan int, 2)
    ch <- 1
    ch <- 2
    close(ch) // обязательно закрыть канал перед итерацией

    // Для каналов range возвращает единственное значение - данные из канала
    // Итерация продолжается пока канал не закрыт
    for value := range ch {
        fmt.Printf("Received: %d\n", value)
    }
}