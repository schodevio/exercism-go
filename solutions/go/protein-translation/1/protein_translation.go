package proteintranslation

import (
	"errors"
)

var CodonsMap = map[string]string{
	"AUG": "Methionine",
	"UUU": "Phenylalanine",
	"UUC": "Phenylalanine",
	"UUA": "Leucine",
	"UUG": "Leucine",
	"UCU": "Serine",
	"UCC": "Serine",
	"UCA": "Serine",
	"UCG": "Serine",
	"UAU": "Tyrosine",
	"UAC": "Tyrosine",
	"UGU": "Cysteine",
	"UGC": "Cysteine",
	"UGG": "Tryptophan",
	"UAA": "STOP",
	"UAG": "STOP",
	"UGA": "STOP",
}

var (
    ErrInvalidBase = errors.New("invalid RNA base")
    ErrStop        = errors.New("stop codon")
)

func FromRNA(rna string) ([]string, error) {
	out := []string{}
		
	for i := 0; i < len(rna); i += 3 {
		if i + 3 > len(rna) {
    		return []string{}, ErrInvalidBase
		}
		
        protein, err := FromCodon(rna[i : i+3])

		if errors.Is(err, ErrStop) {
    		break
		}

        if errors.Is(err, ErrInvalidBase) {
        	return []string{}, err
        }

        out = append(out, protein)
    }

	return out, nil
}

func FromCodon(codon string) (string, error) {
	protein, exists := CodonsMap[codon]

	if !exists {
        return "", ErrInvalidBase
    }

	if protein == "STOP" {
        return "", ErrStop
    }
	
	 return protein, nil
}
