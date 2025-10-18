package main

import (
	"fmt"
	"strings"
)

var words = map[string]int{}
var resultWords = []string{}
var resultWordsValues = []int{}

func AnalyzeText(text string) {
	for k := range words {
		delete(words, k)
	}

	numOfWords := 0
	text = strings.ReplaceAll(text, ".", "")
	text = strings.ReplaceAll(text, ",", "")
	text = strings.ReplaceAll(text, "!", "")
	textWords := strings.Split(text, " ")
	for _, val := range textWords {
		numOfWords++
		val = strings.ToLower(val)
		if _, ok := words[val]; !ok {
			words[val] = 1
		} else {
			words[val]++
		}
	}
	numOfUniqueWords := len(words)
	fmt.Printf("Количество слов: %d\n", numOfWords)
	fmt.Printf("Количество уникальных слов: %d\n", numOfUniqueWords)
	notUniqueWords := getTopWords(words, 5)
	fmt.Printf("Самое часто встречающееся слово: \"%s\" (встречается %d раз)\n", resultWords[0], resultWordsValues[0])
	fmt.Println("Топ-5 самых часто встречающихся слов:")
	for i, _ := range notUniqueWords {
		fmt.Printf("\"%s\": %d раз\n", resultWords[i], resultWordsValues[i])
	}
}

func getTopWords(wordMap map[string]int, n int) []string {
	resultWords = resultWords[:0]
	resultWordsValues = resultWordsValues[:0]
	mostNotUniqueWordKey, mostNotUniqueWordValue := "", 0
	for len(resultWords) != n {
		mostNotUniqueWordKey, mostNotUniqueWordValue = "", 0
		for k, v := range wordMap {
			if v > mostNotUniqueWordValue {
				mostNotUniqueWordValue = v
				mostNotUniqueWordKey = k
			}
		}
		delete(wordMap, mostNotUniqueWordKey)
		resultWords = append(resultWords, mostNotUniqueWordKey)
		resultWordsValues = append(resultWordsValues, mostNotUniqueWordValue)
	}
	return resultWords
}
