package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// countries.dev returns a flatter shape than the old restcountries.com v3.1 API:
// capital is a plain string, name is a plain string, and currencies/languages
// are ARRAYS of objects, not maps keyed by code.
type Country struct {
	Name       string `json:"name"`
	Capital    string `json:"capital"`
	Population int    `json:"population"`
	Region     string `json:"region"`
	Languages  []struct {
		Name string `json:"name"`
	} `json:"languages"`
	Currencies []struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	} `json:"currencies"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: countryfacts <country name>")
		os.Exit(1)
	}
	name := strings.Join(os.Args[1:], " ")

	if err := run(name); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(name string) error {
	base, _ := url.Parse("https://countries.dev/name/" + url.PathEscape(name))

	resp, err := http.Get(base.String())
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("no country found for %q", name)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var result []Country
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("decode failed: %w", err)
	}
	if len(result) == 0 {
		return fmt.Errorf("no country found for %q", name)
	}
	c := result[0]

	var langs []string
	for _, lang := range c.Languages {
		langs = append(langs, lang.Name)
	}

	var currencyText string
	if len(c.Currencies) > 0 {
		cur := c.Currencies[0]
		currencyText = fmt.Sprintf("%s (%s)", cur.Name, cur.Symbol)
	}

	fmt.Printf("%s\n", c.Name)
	fmt.Printf("  Capital:     %s\n", c.Capital)
	fmt.Printf("  Region:      %s\n", c.Region)
	fmt.Printf("  Population:  %s\n", formatNumber(c.Population))
	fmt.Printf("  Languages:   %s\n", strings.Join(langs, ", "))
	fmt.Printf("  Currencies:  %s\n", currencyText)
	return nil
}

func formatNumber(n int) string {
	s := strconv.Itoa(n)
	var result []byte
	for i, digit := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			result = append(result, ',')
		}
		result = append(result, digit)
	}
	return string(result)
}
