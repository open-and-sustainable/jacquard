// Package audit counts retention by item size across ordered filtering stages.
package audit

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/open-and-sustainable/jacquard/internal/buildinfo"
	"github.com/open-and-sustainable/jacquard/internal/contract"
	"github.com/open-and-sustainable/jacquard/internal/jsonutil"
	"github.com/open-and-sustainable/jacquard/internal/validation"
)

func invalid(message string) error {
	return &contract.OperationError{Code: "invalid_request", Message: message}
}

// Sizes calculates cutoffs and every stage/field/bucket cell.
func Sizes(input contract.FunnelInput) (contract.FunnelOutput, error) {
	if input.Items == nil {
		input.Items = []contract.FunnelItem{}
	}
	data, err := json.Marshal(input)
	if err != nil {
		return contract.FunnelOutput{}, invalid(err.Error())
	}
	return sizesRequest(data)
}

// SizesJSON accepts an audit request and returns its canonical report JSON.
func SizesJSON(data []byte) ([]byte, error) {
	output, err := sizesRequest(data)
	if err != nil {
		return nil, err
	}
	return jsonutil.Canonical(output)
}

func sizesRequest(data []byte) (contract.FunnelOutput, error) {
	var output contract.FunnelOutput
	if _, err := jsonutil.Decode(data); err != nil {
		return output, &contract.OperationError{Code: "invalid_json", Message: err.Error()}
	}
	if err := validation.ValidateFunnelInput(string(data)); err != nil {
		return output, invalid(err.Error())
	}
	var input contract.FunnelInput
	if err := json.Unmarshal(data, &input); err != nil {
		return output, invalid(err.Error())
	}
	seenStages := map[string]bool{}
	for _, stage := range input.Stages {
		if strings.TrimSpace(stage) == "" || seenStages[stage] {
			return output, invalid("stage names must be nonblank and unique")
		}
		seenStages[stage] = true
	}
	fields := make([]string, 0, len(input.ReferenceValues))
	cutoffs := map[string][]*big.Int{}
	output = contract.FunnelOutput{JacquardVersion: buildinfo.Version(), Cutoffs: map[string][]json.Number{}, Cells: []contract.FunnelCell{}}
	for field := range input.ReferenceValues {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	for _, field := range fields {
		values := input.ReferenceValues[field]
		if strings.TrimSpace(field) == "" {
			return contract.FunnelOutput{}, invalid("field names must be nonblank")
		}
		positive := []*big.Int{}
		for _, value := range values {
			n, ok := jsonutil.Integer(value)
			if !ok || n.Sign() < 0 {
				return contract.FunnelOutput{}, invalid("reference values must be nonnegative integers")
			}
			if n.Sign() > 0 {
				positive = append(positive, n)
			}
		}
		sort.Slice(positive, func(i, j int) bool { return positive[i].Cmp(positive[j]) < 0 })
		cutoffs[field] = []*big.Int{}
		output.Cutoffs[field] = []json.Number{}
		for k := 1; k <= 10 && len(positive) > 0; k++ {
			index := (len(positive)/10)*k + ((len(positive)%10)*k+9)/10 - 1
			cutoffs[field] = append(cutoffs[field], positive[index])
			output.Cutoffs[field] = append(output.Cutoffs[field], json.Number(positive[index].String()))
		}
	}
	sort.Strings(fields)
	buckets := []string{"missing", "unparsed", "zero"}
	for k := 1; k <= 10; k++ {
		buckets = append(buckets, fmt.Sprintf("positive_decile_%02d", k))
	}
	type cellKey struct{ stage, field, bucket string }
	counts := map[cellKey]int{}
	seenItems := map[string]bool{}
	for _, item := range input.Items {
		if strings.TrimSpace(item.ID) == "" || seenItems[item.ID] {
			return contract.FunnelOutput{}, invalid("item identifiers must be nonblank and unique")
		}
		seenItems[item.ID] = true
		if len(item.PassedStages) == 0 || len(item.PassedStages) > len(input.Stages) {
			return contract.FunnelOutput{}, invalid("passed_stages must be a nonempty prefix of stages")
		}
		for i, stage := range item.PassedStages {
			if stage != input.Stages[i] {
				return contract.FunnelOutput{}, invalid("passed_stages must be a nonempty prefix of stages")
			}
		}
		itemFields := make([]string, 0, len(item.Values))
		for field := range item.Values {
			itemFields = append(itemFields, field)
		}
		sort.Strings(itemFields)
		for _, field := range itemFields {
			if _, ok := cutoffs[field]; !ok {
				return contract.FunnelOutput{}, invalid("unknown measurement field: " + field)
			}
		}
		for _, field := range fields {
			assigned := map[string]bool{}
			if len(item.Values[field]) == 0 {
				assigned["missing"] = true
			}
			for _, value := range item.Values[field] {
				bucket := value.State
				if value.State == "parsed" {
					if value.Value == nil {
						return contract.FunnelOutput{}, invalid("parsed measurement requires a value")
					}
					n, ok := jsonutil.Integer(*value.Value)
					if !ok || n.Sign() < 0 {
						return contract.FunnelOutput{}, invalid("measurements must be nonnegative integers")
					}
					bucket = "zero"
					if n.Sign() > 0 {
						if len(cutoffs[field]) == 0 {
							return contract.FunnelOutput{}, invalid("positive measurement has no positive reference values for " + field)
						}
						index := sort.Search(len(cutoffs[field]), func(i int) bool { return cutoffs[field][i].Cmp(n) >= 0 })
						if index == len(cutoffs[field]) {
							index--
						}
						bucket = buckets[index+3]
					}
				}
				assigned[bucket] = true
			}
			for _, stage := range item.PassedStages {
				for bucket := range assigned {
					counts[cellKey{stage, field, bucket}]++
				}
			}
		}
	}
	for _, stage := range input.Stages {
		for _, field := range fields {
			for _, bucket := range buckets {
				output.Cells = append(output.Cells, contract.FunnelCell{Stage: stage, Field: field, Bucket: bucket, Count: counts[cellKey{stage, field, bucket}]})
			}
		}
	}
	return output, nil
}
