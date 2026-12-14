// Package problem ranks customers by revenue. TopCustomers is the version that shipped; the other variants apply one fix each, and the last applies both.
package problem

import (
	"cmp"
	"fmt"
	"sort"
)

type Order struct {
	Region   string
	Customer string
	Cents    int
}

type Ranked struct {
	Name  string
	Cents int
}

// NewOrders builds a deterministic data set: regions x customers, several orders each.
func NewOrders(regions, customers, ordersPerCustomer int) []Order {
	orders := make([]Order, 0, regions*customers*ordersPerCustomer)
	for region := range regions {
		for customer := range customers {
			for order := range ordersPerCustomer {
				orders = append(orders, Order{fmt.Sprintf("region-%d", region), fmt.Sprintf("customer-%d", customer), 100 + (region*31+customer*17+order*7)%900})
			}
		}
	}
	return orders
}

// TopCustomers is the shipped version: string keys built with Sprintf, and sort.Slice over every key.
func TopCustomers(orders []Order, limit int) []Ranked {
	totals := map[string]int{}
	for _, order := range orders {
		totals[fmt.Sprintf("%s/%s", order.Region, order.Customer)] += order.Cents
	}
	keys := make([]string, 0, len(totals))
	for key := range totals {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(first, second int) bool {
		if totals[keys[first]] != totals[keys[second]] {
			return totals[keys[first]] > totals[keys[second]]
		}
		return keys[first] < keys[second]
	})
	return rankedPrefix(keys, totals, limit)
}

func rankedPrefix(keys []string, totals map[string]int, limit int) []Ranked {
	ranked := make([]Ranked, 0, limit)
	for _, key := range keys[:min(limit, len(keys))] {
		ranked = append(ranked, Ranked{key, totals[key]})
	}
	return ranked
}

type customerKey struct{ region, customer string }

// TopCustomersSortEntries keeps the Sprintf key but sorts typed entries, so the comparator no longer looks up a map.
func TopCustomersSortEntries(orders []Order, limit int) []Ranked {
	totals := map[string]int{}
	for _, order := range orders {
		totals[fmt.Sprintf("%s/%s", order.Region, order.Customer)] += order.Cents
	}
	entries := make([]Ranked, 0, len(totals))
	for key, cents := range totals {
		entries = append(entries, Ranked{key, cents})
	}
	sort.Slice(entries, func(first, second int) bool { return rankedBefore(entries[first], entries[second]) < 0 })
	return entries[:min(limit, len(entries))]
}

// TopCustomersStructKey replaces the Sprintf key with a comparable struct but still sorts keys through a map lookup in the comparator.
func TopCustomersStructKey(orders []Order, limit int) []Ranked {
	totals := map[customerKey]int{}
	for _, order := range orders {
		totals[customerKey{order.Region, order.Customer}] += order.Cents
	}
	keys := make([]customerKey, 0, len(totals))
	for key := range totals {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(first, second int) bool {
		if totals[keys[first]] != totals[keys[second]] {
			return totals[keys[first]] > totals[keys[second]]
		}
		return keys[first].region+"/"+keys[first].customer < keys[second].region+"/"+keys[second].customer
	})
	ranked := make([]Ranked, 0, limit)
	for _, key := range keys[:min(limit, len(keys))] {
		ranked = append(ranked, Ranked{key.region + "/" + key.customer, totals[key]})
	}
	return ranked
}

// TopCustomersBothFixes uses the struct key and sorts typed entries.
func TopCustomersBothFixes(orders []Order, limit int) []Ranked {
	totals := map[customerKey]int{}
	for _, order := range orders {
		totals[customerKey{order.Region, order.Customer}] += order.Cents
	}
	entries := make([]Ranked, 0, len(totals))
	for key, cents := range totals {
		entries = append(entries, Ranked{key.region + "/" + key.customer, cents})
	}
	sort.Slice(entries, func(first, second int) bool { return rankedBefore(entries[first], entries[second]) < 0 })
	return entries[:min(limit, len(entries))]
}

func rankedBefore(first, second Ranked) int {
	return cmp.Or(cmp.Compare(second.Cents, first.Cents), cmp.Compare(first.Name, second.Name))
}
