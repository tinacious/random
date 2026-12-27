/*
Copyright © 2025 Tina Holly <info@tinaciousdesign.com>
*/
package cmd

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tinacious/random/utils"
)

func init() {
	rootCmd.AddCommand(newNameCmd())
}

func newNameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "name",
		Short: "Generate a random name",
		Long: `Generates a random name from a set of names (1000 female, 1000 male, 300 unisex).
When no gender is specified, the entire dataset will be sampled.`,
		Example: `  random name --first 2 --hyphenate-first
  random name --last 2 --hyphenate-last`,
	}

	docsGender, err := utils.AllNameGenderDescriptionsWithKeys()
	if err != nil {
		log.Fatal(err)
	}
	flags := cmd.Flags()
	gender := flags.StringP("gender", "g", "a", fmt.Sprintf("Gender of each first name (options: %s)", strings.Join(docsGender, ", ")))
	first := flags.Int("first", 1, "Number of first names (at least 1)")
	last := flags.Int("last", 1, "Number of last names (at least 1)")
	hyphenateFirst := flags.Bool("hyphenate-first", false, "Join first names with hyphens instead of spaces")
	hyphenateLast := flags.Bool("hyphenate-last", false, "Join last names with hyphens instead of spaces")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if *first < 1 || *last < 1 {
			return fmt.Errorf("--first and --last must each be at least 1")
		}

		supportedGenders, err := utils.AllNameGenderKeys()
		if err != nil {
			return err
		}
		if !slices.Contains(supportedGenders, *gender) {
			return fmt.Errorf("supported genders include: %s", strings.Join(supportedGenders, ", "))
		}

		service := utils.NewPopulatedService()
		nameGender := utils.NameGenderFromString(*gender)
		firstName, err := joinNames(*first, *hyphenateFirst, func() (string, error) {
			return service.RandomFirstName(nameGender)
		})
		if err != nil {
			return err
		}
		lastName, err := joinNames(*last, *hyphenateLast, service.RandomLastName)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintln(cmd.OutOrStdout(), firstName, lastName)
		return err
	}
	return cmd
}

func joinNames(count int, hyphenate bool, next func() (string, error)) (string, error) {
	separator := " "
	if hyphenate {
		separator = "-"
	}

	var names strings.Builder
	for i := range count {
		name, err := next()
		if err != nil {
			return "", err
		}
		if i > 0 {
			names.WriteString(separator)
		}
		names.WriteString(name)
	}
	return names.String(), nil
}
