package Quest_3

import (
	"fmt"
	"sort"
	"strings"
)

func removePunctuation(text string) string {
	punct := []string{".", ",", "!", "?", ";", ":", "-"}
	result := text
	for _, char := range punct {
		result = strings.ReplaceAll(result, char, "")
	}
	return result
}

func KolichestvoSlov(text string) int { // Выдает количество слов в хуете
	lower := strings.ToLower(text)
	a := len(strings.Fields(lower))
	return a
}

func UnikalnyeSlov(text string) int {
	sum := 0
	lower := strings.ToLower(text)
	BezPunct := removePunctuation(lower)
	slova := strings.Fields(BezPunct)

	m := make(map[string]bool)

	for _, i := range slova {
		if _, ok := m[i]; ok { // Если такой ключ уже есть, переходим к return
			continue
		}
		m[i] = true
		sum++
	}
	return sum
}

func countOccurrences(text []string) map[string]int {
	occurrences := make(map[string]int)

	for _, slov := range text {
		occurrences[slov]++
	}
	return occurrences
}

func Samoyechastoye(text string) (string, int) {
	lower := strings.ToLower(text)
	BezPunct := removePunctuation(lower)
	slova := strings.Fields(BezPunct)
	result := countOccurrences(slova)
	sum := 0
	PopSlov := ""
	for povtslov, kolich := range result {
		if kolich > sum {
			sum = kolich
			PopSlov = povtslov
		} else {
			continue
		}
	}
	return PopSlov, sum
}

func SlovoPovt(text string) map[string]int {
	lower := strings.ToLower(text)
	BezPunct := removePunctuation(lower)
	slova := strings.Fields(BezPunct)
	result := countOccurrences(slova)
	m := make(map[string]int)
	for povtslov, kolich := range result {
		m[povtslov] = kolich
	}
	return m
}

func getTopWordsRabochi(wordMap map[string]int, n int) []any {
	keys := make([]string, 0, len(wordMap))
	for k := range wordMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return wordMap[keys[i]] > wordMap[keys[j]]
	})
	sortirovka := make([]any, 0, len(wordMap))
	for _, k := range keys {
		if len(sortirovka) <= n*2-1 {
			sortirovka = append(sortirovka, k, wordMap[k])
		} else {
			break
		}
	}
	return sortirovka
}
func getTopWords(wordMap map[string]int, n int) []any {
	keys := make([]string, 0, len(wordMap))
	for k := range wordMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return wordMap[keys[i]] > wordMap[keys[j]]
	})
	sortirovka := make([]any, 0, len(wordMap))
	for _, k := range keys {
		if len(sortirovka) < n {
			sortirovka = append(sortirovka, k)
		} else {
			break
		}
	}
	return sortirovka
}

func AnalyzeText(text string) {
	a := KolichestvoSlov(text)
	b := UnikalnyeSlov(text)
	c, d := Samoyechastoye(text)
	fmt.Printf("Количество слов: %v\nКоличество уникальных слов: %v\nСамое часто встречающееся слово: \"%v\" (встречается %v раз)", a, b, c, d)
	var bb map[string]int = SlovoPovt(text)
	i := getTopWordsRabochi(bb, 5)
	fmt.Printf("\nТоп-5 самых часто встречающихся слов:")
	for k := 0; k <= 9; k += 2 {
		fmt.Printf("\n\"%v\": %v раз", i[k], i[k+1])
	}
	fmt.Println("")
}
