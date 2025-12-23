package main

import "fmt"

func main() {
    a := []int{1, 2, 3, 4, 5}
    b := []int{4, 5, 6, 7}

    setA := make(map[int]bool)
    for _, x := range a {
        setA[x] = true
    }

    unique, common := []int{}, []int{}

    // Общие элементы (пересечение)
    for _, x := range b {
        if setA[x] {
            common = append(common, x)
        } else {
            unique = append(unique, x)
        }
    }

    // Уникальные из a (те, которых нет в b)
    setB := make(map[int]bool)
    for _, x := range b {
        setB[x] = true
    }
    for _, x := range a {
        if !setB[x] {
            unique = append(unique, x)
        }
    }

    fmt.Println("Уникальные:", unique) // [6 7 1 2 3]
    fmt.Println("Общие:", common)      // [4 5]
}
