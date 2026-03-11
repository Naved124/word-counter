package main

import "strings"
import "bufio"
import "os"
import "fmt"
import "sort"

func main(){

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter Text: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	words := strings.Split(input, " ")
	
	result := map [string] int{}

	for _ , word := range words {
		//for counting upper and lower case as same word
		word = strings.ToLower(word)
		//for removing punctuations from the sentence
		word = strings.Trim(word, ".,!?;:\"'")

		result [word]++
}
	keys := [] string{}
	for key := range result {
		keys = append(keys , key)

	}
	sort.Slice(keys, func (i, j int)bool {
		return result[keys[i]] > result[keys[j]]
	} )


	for _, key := range keys {
		fmt.Println(key, result[key])
}
}