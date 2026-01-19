package main

import (
	"github.com/spf13/cobra"
)

var sdlcCmd = &cobra.Command{
	Use:   "sdlc",
	Short: "SDLC automation commands",
	Long: `Run SDLC automation commands for ideation-to-backlog workflows.

The sdlc command group provides access to OpenCode slash commands that automate
the Software Development Lifecycle from ideation through backlog creation.

Available subcommands:
  prfaq     Generate a PRFAQ document from an idea
  concept   Generate a concept document from an idea
  persona   Generate a user persona from a description
  usecase   Generate a use case document from a description
  hla       Generate high-level architecture documentation
  hld       Generate high-level design documentation
  lld       Generate low-level design documentation
  roadmap   Generate a product roadmap

Examples:
  kdo sdlc prfaq "AI-powered code review tool"
  kdo sdlc concept "Automated testing framework"
  kdo sdlc persona "Senior backend developer at a startup"
  kdo sdlc usecase "User authentication flow"
  kdo sdlc hla
  kdo sdlc hld
  kdo sdlc lld
  kdo sdlc roadmap`,
}

// prfaqCmd generates a PRFAQ document from an idea.
var prfaqCmd = &cobra.Command{
	Use:   "prfaq <idea>",
	Short: "Generate a PRFAQ document from an idea",
	Long: `Generate a PRFAQ (Press Release / Frequently Asked Questions) document from an idea.

The PRFAQ format is a working-backwards approach that starts with the customer
and works backwards to define the product vision and requirements.

Examples:
  kdo sdlc prfaq "AI-powered code review tool"
  kdo sdlc prfaq "Automated testing framework for microservices"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "prfaq", args)
	},
}

// conceptCmd generates a concept document from an idea.
var conceptCmd = &cobra.Command{
	Use:   "concept <idea>",
	Short: "Generate a concept document from an idea",
	Long: `Generate a concept document from an idea.

The concept document captures the core idea, problem statement, and proposed
solution at a high level before diving into detailed requirements.

Examples:
  kdo sdlc concept "AI-powered code review tool"
  kdo sdlc concept "Automated testing framework for microservices"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "concept", args)
	},
}

// personaCmd generates a user persona from a description.
var personaCmd = &cobra.Command{
	Use:   "persona <description>",
	Short: "Generate a user persona from a description",
	Long: `Generate a user persona document from a description.

The persona document defines a representative user archetype including their
goals, pain points, behaviors, and needs to guide product development.

Examples:
  kdo sdlc persona "Senior backend developer at a startup"
  kdo sdlc persona "Product manager at an enterprise company"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "persona", args)
	},
}

// usecaseCmd generates a use case document from a description.
var usecaseCmd = &cobra.Command{
	Use:   "usecase <description>",
	Short: "Generate a use case document from a description",
	Long: `Generate a use case document from a description.

The use case document captures a specific user interaction scenario including
actors, preconditions, main flow, alternative flows, and postconditions.

Examples:
  kdo sdlc usecase "User authentication flow"
  kdo sdlc usecase "Shopping cart checkout process"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "usecase", args)
	},
}

// hlaCmd generates high-level architecture documentation.
var hlaCmd = &cobra.Command{
	Use:   "hla",
	Short: "Generate high-level architecture documentation",
	Long: `Generate high-level architecture (HLA) documentation.

The HLA document describes the overall system architecture including major
components, their interactions, technology choices, and deployment topology.

Examples:
  kdo sdlc hla`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "hla", []string{})
	},
}

// hldCmd generates high-level design documentation.
var hldCmd = &cobra.Command{
	Use:   "hld",
	Short: "Generate high-level design documentation",
	Long: `Generate high-level design (HLD) documentation.

The HLD document provides a detailed design of system components including
interfaces, data models, and interaction patterns at a module level.

Examples:
  kdo sdlc hld`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "hld", []string{})
	},
}

// lldCmd generates low-level design documentation.
var lldCmd = &cobra.Command{
	Use:   "lld",
	Short: "Generate low-level design documentation",
	Long: `Generate low-level design (LLD) documentation.

The LLD document provides detailed implementation specifications including
class diagrams, method signatures, algorithms, and data structures.

Examples:
  kdo sdlc lld`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "lld", []string{})
	},
}

// roadmapCmd generates a product roadmap.
var roadmapCmd = &cobra.Command{
	Use:   "roadmap",
	Short: "Generate a product roadmap",
	Long: `Generate a product roadmap document.

The roadmap document outlines the planned features, milestones, and timeline
for product development across multiple releases or quarters.

Examples:
  kdo sdlc roadmap`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return executeOpenCodeCommand("sdlc", "roadmap", []string{})
	},
}

func init() {
	rootCmd.AddCommand(sdlcCmd)
	sdlcCmd.AddCommand(prfaqCmd)
	sdlcCmd.AddCommand(conceptCmd)
	sdlcCmd.AddCommand(personaCmd)
	sdlcCmd.AddCommand(usecaseCmd)
	sdlcCmd.AddCommand(hlaCmd)
	sdlcCmd.AddCommand(hldCmd)
	sdlcCmd.AddCommand(lldCmd)
	sdlcCmd.AddCommand(roadmapCmd)
}
