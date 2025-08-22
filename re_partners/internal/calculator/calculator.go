package calculator

import (
	"errors"
	"math"
	"sort"
)

type Service interface {
	Calculate(order int, packSizes []int) (map[int]int, error)
}

type service struct{}

func NewService() Service {
	return &service{}
}

func (s *service) Calculate(order int, packSizes []int) (map[int]int, error) {
	if order <= 0 {
		return make(map[int]int), nil
	}
	if len(packSizes) == 0 {
		return nil, errors.New("pack sizes cannot be empty")
	}

	sort.Ints(packSizes)

	if order > packSizes[len(packSizes)-1]*2 && order > 50000 {
		return s.calculateGreedyForLargeNumbers(order, packSizes)
	}

	return s.calculateDP(order, packSizes)
}

func (s *service) calculateDP(order int, packSizes []int) (map[int]int, error) {
	maxPackSize := 0
	if len(packSizes) > 0 {
		maxPackSize = packSizes[len(packSizes)-1]
	}

	limit := order + maxPackSize
	dp := make([]int, limit)
	from := make([]int, limit)

	for i := 1; i < limit; i++ {
		dp[i] = math.MaxInt32
	}

	for i := 1; i < limit; i++ {
		for _, pack := range packSizes {
			if i >= pack && dp[i-pack] != math.MaxInt32 {
				if dp[i-pack]+1 < dp[i] {
					dp[i] = dp[i-pack] + 1
					from[i] = i - pack
				}
			}
		}
	}

	bestTotalItems := -1
	minPacks := math.MaxInt32

	for i := order; i < limit; i++ {
		if dp[i] < minPacks {
			minPacks = dp[i]
			bestTotalItems = i
		}
	}

	if bestTotalItems == -1 {
		return nil, errors.New("could not fulfill order with the given pack sizes")
	}

	result := make(map[int]int)
	curr := bestTotalItems
	for curr > 0 {
		packUsed := curr - from[curr]
		result[packUsed]++
		curr = from[curr]
	}

	return result, nil
}

func (s *service) calculateGreedyForLargeNumbers(order int, packSizes []int) (map[int]int, error) {
	result := make(map[int]int)
	remaining := order

	// Sort descending for greedy approach
	sortedPacks := make([]int, len(packSizes))
	copy(sortedPacks, packSizes)
	sort.Sort(sort.Reverse(sort.IntSlice(sortedPacks)))

	for _, pack := range sortedPacks {
		if remaining >= pack {
			count := remaining / pack
			result[pack] = count
			remaining %= pack
		}
	}

	if remaining > 0 {
		// Handle the remainder with the DP algorithm for accuracy
		remainderPacks, err := s.calculateDP(remaining, packSizes)
		if err != nil {
			// Fallback for remainder if DP fails (e.g., if it's impossible)
			// find the smallest pack that is >= remaining
			smallestSufficientPack := -1
			for i := len(packSizes) - 1; i >= 0; i-- {
				if packSizes[i] >= remaining {
					smallestSufficientPack = packSizes[i]
				}
			}
			if smallestSufficientPack != -1 {
				result[smallestSufficientPack]++
			} else {
				return nil, errors.New("cannot fulfill remaining order")
			}
		} else {
			for pack, count := range remainderPacks {
				result[pack] += count
			}
		}
	}

	return result, nil
}
