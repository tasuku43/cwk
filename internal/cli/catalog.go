package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tasuku43/cwk/internal/domain/authn"
	"github.com/tasuku43/cwk/internal/domain/fault"
	"github.com/tasuku43/cwk/internal/domain/operation"
)

const (
	// ProgramName is intentionally a single bootstrap replacement token.
	ProgramName = "cwk"
)

type commandHandler func(context.Context, *CLI, CommandSpec, operation.Intent, []string) int

// CommandRole describes how a command participates in a deterministic task
// flow. RoleUnknown is the zero value so missing declarations fail closed.
type CommandRole uint8

const (
	RoleUnknown CommandRole = iota
	RoleUtility
	RoleDiscover
	RoleAct
)

func (r CommandRole) String() string {
	switch r {
	case RoleUtility:
		return "utility"
	case RoleDiscover:
		return "discover"
	case RoleAct:
		return "act"
	default:
		return "unknown"
	}
}

func (r CommandRole) validate() error {
	switch r {
	case RoleUtility, RoleDiscover, RoleAct:
		return nil
	default:
		return fmt.Errorf("command role is missing or invalid: %d", r)
	}
}

// ProducedRef declares an opaque reference written to one output field.
type ProducedRef struct {
	Kind  string `json:"kind"`
	Field string `json:"field"`
}

// ConsumedRef declares an opaque reference accepted by one argument.
type ConsumedRef struct {
	Kind     string `json:"kind"`
	Argument string `json:"argument"`
}

// InputSource identifies the public channel through which one command input is
// supplied. InputSourceUnknown is invalid so an omitted source fails closed.
type InputSource string

const (
	InputSourceUnknown       InputSource = ""
	InputSourceArgument      InputSource = "argument"
	InputSourceFlag          InputSource = "flag"
	InputSourceStdin         InputSource = "stdin"
	InputSourceEnvironment   InputSource = "environment"
	InputSourceConfiguration InputSource = "configuration"
)

func (s InputSource) validate() error {
	switch s {
	case InputSourceArgument, InputSourceFlag, InputSourceStdin, InputSourceEnvironment, InputSourceConfiguration:
		return nil
	default:
		return fmt.Errorf("input source is missing or invalid: %q", s)
	}
}

// CommandInput is one machine-readable input contract. ReferenceKind is empty
// only when the input is not an opaque reference.
type CommandInput struct {
	Name              string      `json:"name"`
	Source            InputSource `json:"source"`
	Required          bool        `json:"required"`
	Repeatable        bool        `json:"repeatable,omitempty"`
	Description       string      `json:"description"`
	AllowedValues     []string    `json:"allowed_values"`
	ReferenceKind     string      `json:"reference_kind,omitempty"`
	DeprecatedAliases []string    `json:"-"`
}

// OutputFormat identifies one stable presentation supported by a command.
type OutputFormat string

const (
	OutputFormatUnknown OutputFormat = ""
	OutputFormatNone    OutputFormat = "none"
	OutputFormatText    OutputFormat = "text"
	OutputFormatTSV     OutputFormat = "tsv"
	OutputFormatJSON    OutputFormat = "json"
)

func (f OutputFormat) validate() error {
	switch f {
	case OutputFormatNone, OutputFormatText, OutputFormatTSV, OutputFormatJSON:
		return nil
	default:
		return fmt.Errorf("output format is missing or invalid: %q", f)
	}
}

// OutputFieldType is the stable machine type of one logical output field.
type OutputFieldType string

const (
	OutputFieldTypeUnknown OutputFieldType = ""
	OutputFieldTypeString  OutputFieldType = "string"
	OutputFieldTypeBoolean OutputFieldType = "boolean"
	OutputFieldTypeInteger OutputFieldType = "integer"
	OutputFieldTypeObject  OutputFieldType = "object"
	OutputFieldTypeArray   OutputFieldType = "array"
)

func (t OutputFieldType) validate() error {
	switch t {
	case OutputFieldTypeString, OutputFieldTypeBoolean, OutputFieldTypeInteger, OutputFieldTypeObject, OutputFieldTypeArray:
		return nil
	default:
		return fmt.Errorf("output field type is missing or invalid: %q", t)
	}
}

// OutputField declares one logical field independently of its presentation.
// ReferenceKind is empty only when the field is not an opaque reference.
type OutputField struct {
	Name          string          `json:"name"`
	Type          OutputFieldType `json:"type"`
	Description   string          `json:"description"`
	ReferenceKind string          `json:"reference_kind,omitempty"`
}

// OutputCompleteness states whether a collection is complete or deliberately
// paged. OutputCompletenessUnknown is invalid.
type OutputCompleteness string

const (
	OutputCompletenessUnknown  OutputCompleteness = ""
	OutputCompletenessComplete OutputCompleteness = "complete"
	OutputCompletenessPaged    OutputCompleteness = "paged"
)

func (c OutputCompleteness) validate() error {
	switch c {
	case OutputCompletenessComplete, OutputCompletenessPaged:
		return nil
	default:
		return fmt.Errorf("output completeness is missing or invalid: %q", c)
	}
}

// CommandOutput is the stable logical result and its supported presentations.
// Fields describe values inside JSONEnvelope, never top-level metadata.
type CommandOutput struct {
	Formats           []OutputFormat     `json:"formats"`
	DefaultFormat     OutputFormat       `json:"default_format"`
	Fields            []OutputField      `json:"fields"`
	Completeness      OutputCompleteness `json:"completeness"`
	JSONEnvelope      string             `json:"json_envelope,omitempty"`
	JSONSchemaVersion int                `json:"json_schema_version,omitempty"`
}

// PaginationCompletion states the one machine-readable condition that marks
// traversal complete. A missing, null, or omitted cursor is not completion.
type PaginationCompletion string

const (
	PaginationCompletionUnknown     PaginationCompletion = ""
	PaginationCompletionEmptyCursor PaginationCompletion = "empty_cursor"
)

func (c PaginationCompletion) validate() error {
	if c != PaginationCompletionEmptyCursor {
		return fmt.Errorf("pagination completion is missing or invalid: %q", c)
	}
	return nil
}

// PaginationContract binds one optional public cursor input to the top-level
// string cursor field returned beside schema_version and the JSON envelope.
type PaginationContract struct {
	CursorInput  string               `json:"cursor_input"`
	CursorOutput OutputField          `json:"cursor_output"`
	Completion   PaginationCompletion `json:"completion"`
}

// CommandError declares one stable failure agents may handle without parsing
// undeclared prose. Kind and Code use the exact runtime fault taxonomy;
// MessageGrammar is present when runtime values must remain in the message.
type CommandError struct {
	Code           string             `json:"code"`
	Kind           fault.Kind         `json:"kind"`
	Retryable      bool               `json:"retryable"`
	MessageGrammar string             `json:"message_grammar,omitempty"`
	NextActions    []fault.NextAction `json:"next_actions"`
}

// MutationContract connects a mutating command's public inputs to the target
// and generic impact facts consumed by the project-specific policy gate.
type MutationContract struct {
	TargetKind      string           `json:"target_kind"`
	TargetInputs    []string         `json:"target_inputs"`
	ParentInput     string           `json:"parent_input,omitempty"`
	TargetIDInput   string           `json:"target_id_input,omitempty"`
	PreflightInputs []string         `json:"preflight_inputs,omitempty"`
	Impact          operation.Impact `json:"impact"`
}

// FixedTargetScopeToolLocal is the only supported ownership scope for a fixed
// target. External targets must continue to use opaque-reference discovery.
const FixedTargetScopeToolLocal = "tool_local"

// FixedTargetContract identifies one tool-local singleton selected by the
// exact command path instead of through the opaque-reference graph. StableID
// is public workflow identity, not a credential or externally supplied value.
type FixedTargetContract struct {
	Scope       string `json:"scope"`
	Kind        string `json:"kind"`
	StableID    string `json:"stable_id"`
	Description string `json:"description"`
}

// MarshalJSON projects policy-relevant impact enums as stable words rather
// than implementation-specific integer values.
func (m MutationContract) MarshalJSON() ([]byte, error) {
	type impactDocument struct {
		Cardinality  string `json:"cardinality"`
		Notification string `json:"notification"`
		AccessChange string `json:"access_change"`
		Destructive  string `json:"destructive"`
	}
	type mutationDocument struct {
		TargetKind      string         `json:"target_kind"`
		TargetInputs    []string       `json:"target_inputs"`
		ParentInput     string         `json:"parent_input,omitempty"`
		TargetIDInput   string         `json:"target_id_input,omitempty"`
		PreflightInputs []string       `json:"preflight_inputs,omitempty"`
		Impact          impactDocument `json:"impact"`
	}
	return json.Marshal(mutationDocument{
		TargetKind: m.TargetKind, TargetInputs: m.TargetInputs,
		ParentInput: m.ParentInput, TargetIDInput: m.TargetIDInput, PreflightInputs: m.PreflightInputs,
		Impact: impactDocument{
			Cardinality: m.Impact.Cardinality.String(), Notification: m.Impact.Notification.String(),
			AccessChange: m.Impact.AccessChange.String(), Destructive: m.Impact.Destructive.String(),
		},
	})
}

// AgentContract contains the bounded information needed to invoke and
// interpret a command without exploratory calls. Nil slices mean unknown and
// are invalid; non-nil empty slices explicitly mean none.
type AgentContract struct {
	CapabilityID   string               `json:"capability_id"`
	Outcome        string               `json:"outcome"`
	Inputs         []CommandInput       `json:"inputs"`
	Output         CommandOutput        `json:"output"`
	Pagination     *PaginationContract  `json:"pagination,omitempty"`
	FixedTarget    *FixedTargetContract `json:"fixed_target,omitempty"`
	Prerequisites  []string             `json:"prerequisites"`
	Authentication *authn.Requirement   `json:"authentication,omitempty"`
	Errors         []CommandError       `json:"errors"`
	Mutation       *MutationContract    `json:"mutation,omitempty"`
}

// HumanHelpRecipe is a small catalog-owned workflow shown only in human help.
// Structured exact paths let an active catalog omit the whole recipe when one
// step is unavailable; agent indexes remain unchanged.
type HumanHelpRecipe struct {
	Title string
	Note  string
	Steps []HumanHelpRecipeStep
}

type HumanHelpRecipeStep struct {
	Path string
	Args string
}

// CommandSpec is the single source of truth for dispatch, human help, and the
// machine-readable agent specification.
type CommandSpec struct {
	Path    string
	Summary string
	Args    string
	// DeprecatedAliases are finite compatibility spellings normalized to Path
	// before dispatch. They never become command identity or a second handler.
	DeprecatedAliases []string
	Effect            operation.Effect
	Role              CommandRole
	// Configurable allows this leaf to be omitted from one tool-local command
	// view. False is deliberately the always-visible control-plane default.
	Configurable    bool
	Agent           AgentContract
	HumanRecipes    []HumanHelpRecipe
	HelpConstraints []string
	// ExclusiveInputGroups declare flag groups where exactly one member is
	// required. Parsing and namespace help both derive from this catalog fact.
	ExclusiveInputGroups [][]string
	handler              commandHandler
	chatwork             *chatworkCommandDefinition
}

// Usage returns the complete command invocation without optional prose.
func (s CommandSpec) Usage() string {
	usage := ProgramName + " " + s.Path
	if s.Args != "" {
		usage += " " + s.Args
	}
	return usage
}

// Catalog owns the complete set of public command paths.
type Catalog struct {
	commands []CommandSpec
}

// NewCatalog creates a catalog from declarative command specifications.
func NewCatalog(commands ...CommandSpec) Catalog {
	cloned := make([]CommandSpec, len(commands))
	for index, command := range commands {
		cloned[index] = cloneCommandSpec(command)
	}
	return Catalog{commands: cloned}
}

func declaredCommandError(kind fault.Kind, code string, retryable bool, command, reason string) CommandError {
	return CommandError{
		Kind:        kind,
		Code:        code,
		Retryable:   retryable,
		NextActions: []fault.NextAction{{Command: command, Reason: reason}},
	}
}

func declaredCommandErrorWithMessageGrammar(kind fault.Kind, code string, retryable bool, grammar, command, reason string) CommandError {
	declared := declaredCommandError(kind, code, retryable, command, reason)
	declared.MessageGrammar = grammar
	return declared
}

// DefaultCatalog returns the public CLI contract.
func DefaultCatalog() Catalog {
	commands := []CommandSpec{
		CommandSpec{
			Path:    "doctor",
			Summary: "ローカル環境を読み取り専用で診断する",
			Args:    "[--format tsv|json]",
			Effect:  operation.EffectRead,
			Role:    RoleUtility,
			Agent: AgentContract{
				CapabilityID: "system.diagnostics",
				Outcome:      "検証済みの読み取り専用診断レポートで、ローカル実行環境とコマンド選択状態を確認する",
				Inputs: []CommandInput{
					{Name: "--format", Source: InputSourceFlag, Required: false, Description: "完全なレポートの出力形式を選択します。", AllowedValues: []string{"tsv", "json"}},
				},
				Output: CommandOutput{
					Formats:       []OutputFormat{OutputFormatTSV, OutputFormatJSON},
					DefaultFormat: OutputFormatTSV,
					Fields: []OutputField{
						{Name: "check", Type: OutputFieldTypeString, Description: "安全でない構造文字を可視エスケープで表した、安定した診断名。"},
						{Name: "status", Type: OutputFieldTypeString, Description: "診断結果（pass、warn、fail のいずれか）。"},
						{Name: "detail", Type: OutputFieldTypeString, Description: "安全でない構造文字を可視エスケープで表した診断固有の詳細。check=command-selection の場合、厳密な順序付き文法は `" + commandSelectionDoctorDetailGrammar + "` です。count は負でない10進整数です。"},
					},
					Completeness:      OutputCompletenessComplete,
					JSONEnvelope:      "report",
					JSONSchemaVersion: 1,
				},
				Prerequisites: []string{},
				Errors: []CommandError{
					declaredCommandError(fault.KindInvalidInput, "invalid_arguments", false, "help doctor", "コマンド引数を修正してください。"),
					declaredCommandError(fault.KindRejected, "diagnostic_failed", false, "doctor", "失敗した診断を確認し、ローカルの前提条件を修正してください。"),
					declaredCommandError(fault.KindRejected, "diagnostic_directory_symlink", false, "doctor", commandSelectionDirectorySymlinkRecoveryReason),
					declaredCommandError(fault.KindRejected, "diagnostic_file_symlink", false, "doctor", commandSelectionFileSymlinkRecoveryReason),
					declaredCommandError(fault.KindContract, "output_contract_exceeded", false, "doctor", "上限付き出力契約と診断アダプターを確認してください。"),
					declaredCommandError(fault.KindContract, "output_encoding_failed", false, "doctor", "診断結果のJSON変換を修正してください。"),
					declaredCommandError(fault.KindInternal, "internal_error", false, "doctor", "ローカル診断アダプターを調査してから再試行してください。"),
					declaredCommandError(fault.KindInternal, "output_write_failed", true, "doctor", "書き込み可能な出力ストリームで再試行してください。"),
					declaredCommandError(fault.KindCanceled, "operation_canceled", true, "doctor", "呼び出し元の準備ができたら再試行してください。"),
				},
			},
			handler: runDoctor,
		},
		CommandSpec{
			Path:    "help",
			Summary: "コマンドの簡潔なヘルプを表示する",
			Args:    "[command]",
			Effect:  operation.EffectRead,
			Role:    RoleUtility,
			Agent: AgentContract{
				CapabilityID: "cli.discovery",
				Outcome:      "外部I/Oを行わずに、ルートまたは名前空間から正確なコマンドと簡潔な使用法を確認する",
				Inputs: []CommandInput{
					{Name: "command", Source: InputSourceArgument, Required: false, Description: "完全一致するコマンドパスまたは正規のコマンド名前空間を選択します。", AllowedValues: []string{}},
				},
				Output: CommandOutput{
					Formats:       []OutputFormat{OutputFormatText},
					DefaultFormat: OutputFormatText,
					Fields: []OutputField{
						{Name: "usage", Type: OutputFieldTypeString, Description: "そのまま呼び出しを組み立てられる使用法。"},
						{Name: "flags", Type: OutputFieldTypeArray, Description: "各フラグの型、必須性、簡潔な説明。"},
						{Name: "constraints", Type: OutputFieldTypeArray, Description: "該当する場合の入力併用制約。"},
						{Name: "examples", Type: OutputFieldTypeArray, Description: "該当する場合の最大二件の使用例。"},
					},
					Completeness: OutputCompletenessComplete,
				},
				Prerequisites: []string{},
				Errors: []CommandError{
					declaredCommandError(fault.KindInvalidInput, "invalid_arguments", false, "help", "ルートヘルプにあるコマンドパスまたは名前空間を指定し、廃止済みの agent 形式ではなく --help を使用してください。"),
					declaredCommandError(fault.KindInternal, "output_write_failed", true, "help", "書き込み可能な出力ストリームで再試行してください。"),
					declaredCommandError(fault.KindCanceled, "operation_canceled", true, "help", "呼び出し元の準備ができたら再試行してください。"),
				},
			},
			handler: runHelp,
		},
		CommandSpec{
			Path:    "version",
			Summary: "バージョン情報を表示する",
			Effect:  operation.EffectRead,
			Role:    RoleUtility,
			Agent: AgentContract{
				CapabilityID: "cli.version",
				Outcome:      "実行ファイルのバージョンと、任意のソースコミット識別子を確認する",
				Inputs:       []CommandInput{},
				Output: CommandOutput{
					Formats:       []OutputFormat{OutputFormatText},
					DefaultFormat: OutputFormatText,
					Fields: []OutputField{
						{Name: "version", Type: OutputFieldTypeString, Description: "実行ファイルのバージョン（リリース情報または検証済みモジュール情報）。"},
						{Name: "commit", Type: OutputFieldTypeString, Description: "実行ファイルに任意で埋め込まれたソースコミット。"},
					},
					Completeness: OutputCompletenessComplete,
				},
				Prerequisites: []string{},
				Errors: []CommandError{
					declaredCommandError(fault.KindInvalidInput, "invalid_arguments", false, "help version", "コマンド引数を付けずに version を実行してください。"),
					declaredCommandError(fault.KindInternal, "output_write_failed", true, "version", "書き込み可能な出力ストリームで再試行してください。"),
					declaredCommandError(fault.KindCanceled, "operation_canceled", true, "version", "呼び出し元の準備ができたら再試行してください。"),
				},
			},
			handler: runVersion,
		},
	}
	commands = append(commands, configCommandSpecs()...)
	commands = append(commands, chatworkCommandSpecs()...)
	commands = append(commands, messageLinkCommandSpec(), messageLinkOutputCommandSpec())
	return NewCatalog(commands...)
}

// Validate rejects incomplete command declarations before any handler runs.
func (c Catalog) Validate() error {
	if len(c.commands) == 0 {
		return fmt.Errorf("command catalog is empty")
	}
	seen := make(map[string]struct{}, len(c.commands))
	aliases := make(map[string]string)
	type commandAlias struct {
		path  string
		owner string
	}
	aliasOrder := make([]commandAlias, 0)
	producedKinds := make(map[string][]string)
	consumedKinds := make(map[string][]string)
	paginationKindOwners := make(map[string]string)
	for index, command := range c.commands {
		if err := operation.ValidateCommandPath(command.Path); err != nil {
			return fmt.Errorf("catalog command %d: %w", index, err)
		}
		for _, alias := range command.DeprecatedAliases {
			if err := operation.ValidateCommandPath(alias); err != nil {
				return fmt.Errorf("catalog command %q has invalid deprecated alias %q: %w", command.Path, alias, err)
			}
			if alias == command.Path {
				return fmt.Errorf("catalog command %q repeats its canonical path as a deprecated alias", command.Path)
			}
			if owner, exists := aliases[alias]; exists {
				return fmt.Errorf("catalog deprecated alias %q is shared by %q and %q", alias, owner, command.Path)
			}
			for _, existing := range aliasOrder {
				if strings.HasPrefix(alias, existing.path+" ") || strings.HasPrefix(existing.path, alias+" ") {
					return fmt.Errorf("catalog deprecated aliases %q for %q and %q for %q collide at a command/namespace boundary", existing.path, existing.owner, alias, command.Path)
				}
			}
			aliases[alias] = command.Path
			aliasOrder = append(aliasOrder, commandAlias{path: alias, owner: command.Path})
		}
		if err := validateContractText("command summary", command.Summary); err != nil {
			return fmt.Errorf("catalog command %q has an invalid summary", command.Path)
		}
		if len(command.Summary) > maxRootHelpSummaryBytes {
			return fmt.Errorf("catalog command %q root help summary exceeds %d encoded bytes", command.Path, maxRootHelpSummaryBytes)
		}
		if !utf8.ValidString(command.Args) || strings.TrimSpace(command.Args) != command.Args ||
			strings.IndexFunc(command.Args, isUnsafeContractRune) >= 0 {
			return fmt.Errorf("catalog command %q has invalid argument syntax", command.Path)
		}
		if err := command.Effect.Validate(); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := command.Role.validate(); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := validateAgentContract(command); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := validateHumanHelpRecipes(command.HumanRecipes); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := validateHelpConstraints(command.HelpConstraints); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := validateExclusiveInputGroups(command); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if err := validateCommandReferenceRole(command); err != nil {
			return fmt.Errorf("catalog command %q: %w", command.Path, err)
		}
		if command.handler == nil {
			return fmt.Errorf("catalog command %q has no handler", command.Path)
		}
		for existing := range seen {
			if strings.HasPrefix(command.Path, existing+" ") || strings.HasPrefix(existing, command.Path+" ") {
				return fmt.Errorf("catalog command paths %q and %q collide at a command/namespace boundary", existing, command.Path)
			}
		}
		if _, exists := seen[command.Path]; exists {
			return fmt.Errorf("catalog contains duplicate command %q", command.Path)
		}
		seen[command.Path] = struct{}{}
		for _, produced := range command.ProducedRefs() {
			producedKinds[produced.Kind] = append(producedKinds[produced.Kind], command.Path)
		}
		for _, consumed := range command.ConsumedRefs() {
			consumedKinds[consumed.Kind] = append(consumedKinds[consumed.Kind], command.Path)
		}
		if command.Agent.Pagination != nil {
			paginationKindOwners[command.Agent.Pagination.CursorOutput.ReferenceKind] = command.Path
		}
	}
	for alias, owner := range aliases {
		if _, exists := seen[alias]; exists {
			return fmt.Errorf("catalog deprecated alias %q for %q collides with a canonical command", alias, owner)
		}
		for path := range seen {
			if strings.HasPrefix(alias, path+" ") || strings.HasPrefix(path, alias+" ") {
				return fmt.Errorf("catalog deprecated alias %q for %q collides with command boundary %q", alias, owner, path)
			}
		}
	}
	for kind, owner := range paginationKindOwners {
		producers := producedKinds[kind]
		consumers := consumedKinds[kind]
		if len(producers) != 1 || producers[0] != owner || len(consumers) != 1 || consumers[0] != owner {
			return fmt.Errorf("pagination reference kind %q must be dedicated to command %q", kind, owner)
		}
	}
	for kind, producers := range producedKinds {
		if len(consumedKinds[kind]) == 0 {
			return fmt.Errorf("reference kind %q is produced by %s but has no consumer", kind, strings.Join(producers, ", "))
		}
	}
	for kind, consumers := range consumedKinds {
		if len(producedKinds[kind]) == 0 {
			return fmt.Errorf("reference kind %q is consumed by %s but has no producer", kind, strings.Join(consumers, ", "))
		}
	}
	if err := validateReferenceReachability(c.commands); err != nil {
		return err
	}
	for _, command := range c.commands {
		if output := renderCommandHelp(command, c.commands); len(output) > maxExactHelpBytes {
			return fmt.Errorf("catalog command %q exact help exceeds %d encoded bytes", command.Path, maxExactHelpBytes)
		}
		for _, declaredError := range command.Agent.Errors {
			for _, action := range declaredError.NextActions {
				nextCommand, err := c.resolveRecoveryCommand(action.Command)
				if err != nil {
					return fmt.Errorf("catalog command %q error %q: %w", command.Path, declaredError.Code, err)
				}
				if declaredError.Code == "unclassified_mutation_outcome" && nextCommand.Effect != operation.EffectRead {
					return fmt.Errorf("catalog command %q error %q must point to a read-only reconciliation command", command.Path, declaredError.Code)
				}
			}
		}
	}
	return nil
}

func validateHumanHelpRecipes(recipes []HumanHelpRecipe) error {
	for recipeIndex, recipe := range recipes {
		if err := validateContractText("human help recipe title", recipe.Title); err != nil {
			return fmt.Errorf("human help recipe %d has an invalid title", recipeIndex)
		}
		if recipe.Note != "" {
			if err := validateContractText("human help recipe note", recipe.Note); err != nil {
				return fmt.Errorf("human help recipe %d has an invalid note", recipeIndex)
			}
		}
		if len(recipe.Steps) == 0 {
			return fmt.Errorf("human help recipe %d has no steps", recipeIndex)
		}
		for stepIndex, step := range recipe.Steps {
			if err := operation.ValidateCommandPath(step.Path); err != nil {
				return fmt.Errorf("human help recipe %d step %d has an invalid command path", recipeIndex, stepIndex)
			}
			if !utf8.ValidString(step.Args) || strings.TrimSpace(step.Args) != step.Args ||
				strings.IndexFunc(step.Args, isUnsafeContractRune) >= 0 {
				return fmt.Errorf("human help recipe %d step %d has invalid arguments", recipeIndex, stepIndex)
			}
		}
	}
	return nil
}

func validateHelpConstraints(constraints []string) error {
	for index, constraint := range constraints {
		if err := validateContractText("help constraint", constraint); err != nil {
			return fmt.Errorf("help constraint %d is invalid", index)
		}
	}
	return nil
}

func validateExclusiveInputGroups(command CommandSpec) error {
	inputs := make(map[string]CommandInput, len(command.Agent.Inputs))
	for _, input := range command.Agent.Inputs {
		inputs[input.Name] = input
	}
	grouped := make(map[string]struct{})
	for _, group := range command.ExclusiveInputGroups {
		if len(group) < 2 {
			return fmt.Errorf("exclusive input group requires at least two flags")
		}
		seen := make(map[string]struct{}, len(group))
		for _, name := range group {
			input, exists := inputs[name]
			if !exists || input.Source != InputSourceFlag {
				return fmt.Errorf("exclusive input group names an unknown or non-flag input %q", name)
			}
			if input.Required {
				return fmt.Errorf("exclusive input group member %q must not also be individually required", name)
			}
			if _, duplicate := seen[name]; duplicate {
				return fmt.Errorf("exclusive input group repeats %q", name)
			}
			if _, duplicate := grouped[name]; duplicate {
				return fmt.Errorf("input %q belongs to more than one exclusive input group", name)
			}
			seen[name] = struct{}{}
			grouped[name] = struct{}{}
		}
	}
	return nil
}

// resolveRecoveryCommand validates the deliberately small recovery grammar:
// either one exact command path, or help followed by one exact command path or
// canonical namespace. Argument-bearing recovery needs a future typed contract
// rather than an unchecked prose suffix.
func (c Catalog) resolveRecoveryCommand(value string) (CommandSpec, error) {
	words := strings.Fields(value)
	if len(words) == 0 || strings.Join(words, " ") != value {
		return CommandSpec{}, fmt.Errorf("next command %q is not canonical", value)
	}
	if command, found := c.Lookup(value); found {
		return command, nil
	}
	if words[0] != "help" || len(words) == 1 {
		return CommandSpec{}, fmt.Errorf("next command %q is not an exact catalog path", value)
	}
	help, found := c.Lookup("help")
	if !found {
		return CommandSpec{}, fmt.Errorf("next command %q requires the catalog help command", value)
	}
	hasSelector := false
	for _, input := range help.Agent.Inputs {
		if input.Name == "command" && input.Source == InputSourceArgument && !input.Required {
			hasSelector = true
			break
		}
	}
	if !hasSelector {
		return CommandSpec{}, fmt.Errorf("next command %q requires help to declare its optional command selector", value)
	}
	selector := strings.Join(words[1:], " ")
	selected, _ := c.Select(selector)
	if len(selected) == 0 {
		return CommandSpec{}, fmt.Errorf("next command %q has an unknown help selector", value)
	}
	return help, nil
}

func validateAgentContract(command CommandSpec) error {
	contract := command.Agent
	if err := validateCapabilityID(contract.CapabilityID); err != nil {
		return err
	}
	if err := validateContractText("outcome", contract.Outcome); err != nil {
		return err
	}
	if contract.FixedTarget != nil {
		if contract.FixedTarget.Scope != FixedTargetScopeToolLocal {
			return fmt.Errorf("fixed target scope must be %q", FixedTargetScopeToolLocal)
		}
		if err := validateReferenceName(contract.FixedTarget.Kind); err != nil {
			return fmt.Errorf("fixed target kind: %w", err)
		}
		if err := validateContractText("fixed target stable ID", contract.FixedTarget.StableID); err != nil ||
			strings.IndexFunc(contract.FixedTarget.StableID, unicode.IsSpace) >= 0 {
			return fmt.Errorf("agent fixed target stable ID is missing or invalid")
		}
		if err := validateContractText("fixed target description", contract.FixedTarget.Description); err != nil {
			return err
		}
	}
	if contract.Inputs == nil {
		return fmt.Errorf("agent inputs are unknown; use an explicit empty list when there are none")
	}
	seenInputs := make(map[string]struct{}, len(contract.Inputs))
	inputsByName := make(map[string]CommandInput, len(contract.Inputs))
	commandLineInputs := make(map[string]struct{})
	inputNamesAndAliases := make(map[string]string, len(contract.Inputs))
	for index, input := range contract.Inputs {
		if err := input.Source.validate(); err != nil {
			return fmt.Errorf("agent input %d: %w", index, err)
		}
		if err := validateInputName(input); err != nil {
			return fmt.Errorf("agent input %d: %w", index, err)
		}
		if input.Repeatable && input.Source != InputSourceFlag {
			return fmt.Errorf("agent input %q may be repeatable only when it is a flag", input.Name)
		}
		if err := validateContractText("input description", input.Description); err != nil {
			return fmt.Errorf("agent input %q: %w", input.Name, err)
		}
		if input.AllowedValues == nil {
			return fmt.Errorf("agent input %q allowed values are unknown; use an explicit empty list for free-form values", input.Name)
		}
		seenValues := make(map[string]struct{}, len(input.AllowedValues))
		for _, value := range input.AllowedValues {
			if err := validateContractText("input allowed value", value); err != nil {
				return fmt.Errorf("agent input %q: %w", input.Name, err)
			}
			if _, exists := seenValues[value]; exists {
				return fmt.Errorf("agent input %q allowed value %q is declared more than once", input.Name, value)
			}
			seenValues[value] = struct{}{}
		}
		if _, exists := seenInputs[input.Name]; exists {
			return fmt.Errorf("agent input %q is declared more than once", input.Name)
		}
		if owner, exists := inputNamesAndAliases[input.Name]; exists {
			return fmt.Errorf("agent input %q collides with deprecated alias owned by %q", input.Name, owner)
		}
		seenInputs[input.Name] = struct{}{}
		inputNamesAndAliases[input.Name] = input.Name
		inputsByName[input.Name] = input
		if len(input.DeprecatedAliases) > 0 && input.Source != InputSourceFlag {
			return fmt.Errorf("agent input %q may declare deprecated aliases only when it is a flag", input.Name)
		}
		for _, alias := range input.DeprecatedAliases {
			if err := validateInputName(CommandInput{Name: alias, Source: InputSourceFlag}); err != nil {
				return fmt.Errorf("agent input %q deprecated alias: %w", input.Name, err)
			}
			if alias == input.Name {
				return fmt.Errorf("agent input %q repeats its canonical name as a deprecated alias", input.Name)
			}
			if owner, exists := inputNamesAndAliases[alias]; exists {
				return fmt.Errorf("agent input %q deprecated alias %q collides with %q", input.Name, alias, owner)
			}
			inputNamesAndAliases[alias] = input.Name
		}
		if input.ReferenceKind != "" {
			if err := validateReferenceName(input.ReferenceKind); err != nil {
				return fmt.Errorf("agent input %q reference kind: %w", input.Name, err)
			}
			if len(input.AllowedValues) != 0 {
				return fmt.Errorf("agent reference input %q must accept opaque values rather than an enumeration", input.Name)
			}
		}
		if input.Source == InputSourceArgument || input.Source == InputSourceFlag {
			commandLineInputs[input.Name] = struct{}{}
		}
	}
	syntaxInputs, err := parseArgumentSyntaxInputs(command.Args)
	if err != nil {
		return err
	}
	for input := range commandLineInputs {
		syntax, exists := syntaxInputs[input]
		if !exists {
			return fmt.Errorf("agent input %q is not present in argument syntax %q", input, command.Args)
		}
		declared := inputsByName[input]
		if declared.Required != syntax.Required {
			return fmt.Errorf("agent input %q required=%t does not match argument syntax required=%t", input, declared.Required, syntax.Required)
		}
		if !equalStrings(declared.AllowedValues, syntax.AllowedValues) {
			return fmt.Errorf("agent input %q allowed values %v do not match argument syntax values %v", input, declared.AllowedValues, syntax.AllowedValues)
		}
	}
	for input := range syntaxInputs {
		if _, exists := commandLineInputs[input]; !exists {
			return fmt.Errorf("argument syntax input %q is not described by the agent contract", input)
		}
	}

	if contract.Output.Formats == nil || len(contract.Output.Formats) == 0 {
		return fmt.Errorf("agent output formats are unknown")
	}
	seenFormats := make(map[OutputFormat]struct{}, len(contract.Output.Formats))
	for _, format := range contract.Output.Formats {
		if err := format.validate(); err != nil {
			return err
		}
		if _, exists := seenFormats[format]; exists {
			return fmt.Errorf("agent output format %q is declared more than once", format)
		}
		seenFormats[format] = struct{}{}
	}
	if err := contract.Output.DefaultFormat.validate(); err != nil {
		return fmt.Errorf("agent default output format: %w", err)
	}
	if _, exists := seenFormats[contract.Output.DefaultFormat]; !exists {
		return fmt.Errorf("agent default output format %q is not supported", contract.Output.DefaultFormat)
	}
	if _, none := seenFormats[OutputFormatNone]; none && len(seenFormats) != 1 {
		return fmt.Errorf("none output format cannot be combined with another format")
	}
	if contract.Output.Fields == nil {
		return fmt.Errorf("agent output fields are unknown; use an explicit empty list when there are none")
	}
	if _, none := seenFormats[OutputFormatNone]; none {
		if len(contract.Output.Fields) != 0 {
			return fmt.Errorf("none output format must not declare fields")
		}
	} else if len(contract.Output.Fields) == 0 {
		return fmt.Errorf("agent output must declare at least one field")
	}
	seenFields := make(map[string]struct{}, len(contract.Output.Fields))
	for index, field := range contract.Output.Fields {
		if err := validateOutputFieldName(field.Name); err != nil {
			return fmt.Errorf("agent output field %d: %w", index, err)
		}
		if err := field.Type.validate(); err != nil {
			return fmt.Errorf("agent output field %q: %w", field.Name, err)
		}
		if err := validateContractText("output field description", field.Description); err != nil {
			return fmt.Errorf("agent output field %q: %w", field.Name, err)
		}
		if _, exists := seenFields[field.Name]; exists {
			return fmt.Errorf("agent output field %q is declared more than once", field.Name)
		}
		seenFields[field.Name] = struct{}{}
		if field.ReferenceKind != "" {
			if err := validateReferenceName(field.ReferenceKind); err != nil {
				return fmt.Errorf("agent output field %q reference kind: %w", field.Name, err)
			}
			if field.Type != OutputFieldTypeString && field.Type != OutputFieldTypeArray {
				return fmt.Errorf("agent output reference field %q must have string or array type", field.Name)
			}
		}
	}
	if err := contract.Output.Completeness.validate(); err != nil {
		return err
	}
	_, supportsJSON := seenFormats[OutputFormatJSON]
	if supportsJSON {
		if err := validateOutputFieldName(contract.Output.JSONEnvelope); err != nil {
			return fmt.Errorf("agent JSON envelope: %w", err)
		}
		if contract.Output.JSONSchemaVersion <= 0 {
			return fmt.Errorf("agent JSON schema version must be positive")
		}
	} else if contract.Output.JSONEnvelope != "" || contract.Output.JSONSchemaVersion != 0 {
		return fmt.Errorf("agent JSON metadata requires JSON output support")
	}
	if err := validatePaginationContract(contract.Output, contract.Pagination, inputsByName); err != nil {
		return err
	}

	if contract.Prerequisites == nil {
		return fmt.Errorf("agent prerequisites are unknown; use an explicit empty list when there are none")
	}
	seenPrerequisites := make(map[string]struct{}, len(contract.Prerequisites))
	for index, prerequisite := range contract.Prerequisites {
		if err := validateContractText(fmt.Sprintf("prerequisite %d", index), prerequisite); err != nil {
			return err
		}
		if _, exists := seenPrerequisites[prerequisite]; exists {
			return fmt.Errorf("agent prerequisite %q is declared more than once", prerequisite)
		}
		seenPrerequisites[prerequisite] = struct{}{}
	}
	if contract.Authentication != nil {
		if err := contract.Authentication.Validate(); err != nil {
			return fmt.Errorf("agent authentication requirement: %w", err)
		}
	}

	if contract.Errors == nil || len(contract.Errors) == 0 {
		return fmt.Errorf("agent error contract is unknown")
	}
	seenErrors := make(map[string]CommandError, len(contract.Errors))
	for index, declaredError := range contract.Errors {
		if declaredError.NextActions == nil || len(declaredError.NextActions) == 0 {
			return fmt.Errorf("agent error %q next actions are unknown", declaredError.Code)
		}
		candidate := fault.New(
			declaredError.Kind,
			declaredError.Code,
			"catalog-declared failure",
			declaredError.Retryable,
			declaredError.NextActions...,
		)
		if err := candidate.Validate(); err != nil {
			return fmt.Errorf("agent error %d: %w", index, err)
		}
		if declaredError.MessageGrammar != "" {
			if err := validateContractText("error message grammar", declaredError.MessageGrammar); err != nil {
				return fmt.Errorf("agent error %q: %w", declaredError.Code, err)
			}
		}
		for _, action := range declaredError.NextActions {
			if err := validateContractText("error next command", action.Command); err != nil {
				return fmt.Errorf("agent error %q: %w", declaredError.Code, err)
			}
			if err := validateContractText("error next reason", action.Reason); err != nil {
				return fmt.Errorf("agent error %q: %w", declaredError.Code, err)
			}
		}
		if _, exists := seenErrors[declaredError.Code]; exists {
			return fmt.Errorf("agent error code %q is declared more than once", declaredError.Code)
		}
		seenErrors[declaredError.Code] = declaredError
	}
	if err := requireAgentError(seenErrors, "operation_canceled", fault.KindCanceled, true); err != nil {
		return err
	}
	if _, noOutput := seenFormats[OutputFormatNone]; !noOutput {
		if err := requireAgentError(seenErrors, "output_write_failed", fault.KindInternal, true); err != nil {
			return err
		}
	}
	if contract.Authentication != nil {
		for _, required := range []struct {
			code      string
			kind      fault.Kind
			retryable bool
		}{
			{code: "missing_authentication_context", kind: fault.KindContract},
			{code: "missing_authenticated_action", kind: fault.KindContract},
			{code: "invalid_authentication_requirement", kind: fault.KindContract},
			{code: "missing_authenticator", kind: fault.KindAuthentication},
			{code: "missing_authentication_clock", kind: fault.KindContract},
			{code: "invalid_authentication_session", kind: fault.KindAuthentication},
			{code: "authentication_evaluation_failed", kind: fault.KindContract},
			{code: "insufficient_authentication_capability", kind: fault.KindPermission},
			{code: "authentication_expired", kind: fault.KindAuthentication},
			{code: "authentication_context_mismatch", kind: fault.KindAuthentication},
			{code: "authentication_failed", kind: fault.KindAuthentication},
			{code: "authentication_canceled", kind: fault.KindCanceled},
			{code: "unclassified_authenticated_action_error", kind: fault.KindInternal},
		} {
			if err := requireAgentError(seenErrors, required.code, required.kind, required.retryable); err != nil {
				return err
			}
		}
	}

	if command.Effect == operation.EffectRead {
		if contract.Mutation != nil {
			return fmt.Errorf("read command must not declare a mutation contract")
		}
		return nil
	}
	if contract.Mutation == nil {
		return fmt.Errorf("mutating command must declare a mutation contract")
	}
	for _, required := range []struct {
		code      string
		kind      fault.Kind
		retryable bool
	}{
		{code: "invalid_mutation_contract", kind: fault.KindContract},
		{code: "missing_mutation_action", kind: fault.KindContract},
		{code: "missing_mutation_policy", kind: fault.KindRejected},
		{code: "mutation_rejected", kind: fault.KindRejected},
		{code: "unclassified_mutation_outcome", kind: fault.KindContract},
	} {
		if err := requireAgentError(seenErrors, required.code, required.kind, required.retryable); err != nil {
			return err
		}
	}
	mutation := contract.Mutation
	if err := validateReferenceName(mutation.TargetKind); err != nil {
		return fmt.Errorf("mutation target kind: %w", err)
	}
	if mutation.TargetInputs == nil {
		return fmt.Errorf("mutation target inputs are unknown")
	}
	if contract.FixedTarget == nil && len(mutation.TargetInputs) == 0 {
		return fmt.Errorf("mutation target inputs are unknown")
	}
	seenTargets := make(map[string]struct{}, len(mutation.TargetInputs))
	for _, name := range mutation.TargetInputs {
		if _, exists := seenInputs[name]; !exists {
			return fmt.Errorf("mutation target input %q is not a structured input", name)
		}
		if _, exists := seenTargets[name]; exists {
			return fmt.Errorf("mutation target input %q is declared more than once", name)
		}
		seenTargets[name] = struct{}{}
	}
	seenPreflightInputs := make(map[string]struct{}, len(mutation.PreflightInputs))
	for _, name := range mutation.PreflightInputs {
		if _, exists := seenPreflightInputs[name]; exists {
			return fmt.Errorf("mutation preflight input %q is declared more than once", name)
		}
		input, exists := inputsByName[name]
		if !exists {
			return fmt.Errorf("mutation preflight input %q is not a structured input", name)
		}
		if input.Source != InputSourceArgument && input.Source != InputSourceFlag {
			return fmt.Errorf("mutation preflight input %q must be a command argument or flag", name)
		}
		if input.ReferenceKind == "" {
			return fmt.Errorf("mutation preflight input %q must consume an opaque reference", name)
		}
		if err := validateReferenceName(input.ReferenceKind); err != nil {
			return fmt.Errorf("mutation preflight input %q reference kind: %w", name, err)
		}
		if _, exists := seenTargets[name]; exists {
			return fmt.Errorf("mutation preflight input %q must not be included in target_inputs", name)
		}
		if name == mutation.ParentInput || name == mutation.TargetIDInput {
			return fmt.Errorf("mutation preflight input %q must not also bind a target role", name)
		}
		seenPreflightInputs[name] = struct{}{}
	}
	if err := mutation.Impact.Validate(); err != nil {
		return fmt.Errorf("mutation impact: %w", err)
	}
	if contract.FixedTarget != nil {
		if mutation.TargetKind != contract.FixedTarget.Kind {
			return fmt.Errorf("fixed-target mutation target kind must match fixed target kind %q", contract.FixedTarget.Kind)
		}
		if len(mutation.PreflightInputs) != 0 {
			return fmt.Errorf("fixed-target mutation must not declare preflight reference inputs")
		}
		if len(mutation.TargetInputs) != 0 {
			return fmt.Errorf("fixed-target mutation target_inputs must be explicitly empty")
		}
		if mutation.ParentInput != "" || mutation.TargetIDInput != "" {
			return fmt.Errorf("fixed-target mutation must not declare parent_input or target_id_input")
		}
		return nil
	}
	if command.Effect == operation.EffectCreate {
		if mutation.ParentInput == "" || mutation.TargetIDInput != "" {
			return fmt.Errorf("create mutation requires parent_input and must not declare target_id_input")
		}
		parent, err := validateMutationBinding(mutation.ParentInput, mutation.TargetInputs, inputsByName)
		if err != nil {
			return fmt.Errorf("create mutation parent: %w", err)
		}
		if parent.ReferenceKind == "" {
			return fmt.Errorf("create mutation parent input must consume an opaque reference")
		}
		if len(mutation.TargetInputs) != 1 {
			return fmt.Errorf("create mutation target_inputs must contain only parent_input")
		}
	}
	if command.Effect == operation.EffectWrite {
		if mutation.TargetIDInput == "" {
			return fmt.Errorf("write mutation requires target_id_input")
		}
		target, err := validateMutationBinding(mutation.TargetIDInput, mutation.TargetInputs, inputsByName)
		if err != nil {
			return fmt.Errorf("write mutation target ID: %w", err)
		}
		if target.ReferenceKind == "" || target.ReferenceKind != mutation.TargetKind {
			return fmt.Errorf("write mutation target ID must consume the opaque %q reference", mutation.TargetKind)
		}
		expectedTargetInputs := 1
		if mutation.ParentInput != "" {
			if mutation.ParentInput == mutation.TargetIDInput {
				return fmt.Errorf("write mutation parent_input and target_id_input must be distinct")
			}
			parent, err := validateMutationBinding(mutation.ParentInput, mutation.TargetInputs, inputsByName)
			if err != nil {
				return fmt.Errorf("write mutation parent: %w", err)
			}
			if parent.ReferenceKind == "" {
				return fmt.Errorf("write mutation parent input must consume an opaque reference")
			}
			expectedTargetInputs++
		}
		if len(mutation.TargetInputs) != expectedTargetInputs {
			return fmt.Errorf("write mutation target_inputs must contain only target_id_input and optional parent_input")
		}
	}
	return nil
}

func validateMutationBinding(name string, targetInputs []string, inputs map[string]CommandInput) (CommandInput, error) {
	input, exists := inputs[name]
	if !exists {
		return CommandInput{}, fmt.Errorf("input %q is not a structured input", name)
	}
	if input.Source != InputSourceArgument && input.Source != InputSourceFlag {
		return CommandInput{}, fmt.Errorf("input %q must be a command argument or flag", name)
	}
	if !input.Required {
		return CommandInput{}, fmt.Errorf("input %q must be required", name)
	}
	for _, target := range targetInputs {
		if target == name {
			return input, nil
		}
	}
	return CommandInput{}, fmt.Errorf("input %q is not included in target_inputs", name)
}

func validatePaginationContract(output CommandOutput, pagination *PaginationContract, inputs map[string]CommandInput) error {
	switch output.Completeness {
	case OutputCompletenessComplete:
		if pagination != nil {
			return fmt.Errorf("complete output must not declare a pagination binding")
		}
		return nil
	case OutputCompletenessPaged:
		if pagination == nil {
			return fmt.Errorf("paged output must declare a pagination binding")
		}
	default:
		return nil // Completeness validation reports the governing error.
	}
	if len(output.Formats) != 1 || output.Formats[0] != OutputFormatJSON || output.DefaultFormat != OutputFormatJSON {
		return fmt.Errorf("paged output must support only JSON and use JSON as its default format")
	}

	cursorInput, exists := inputs[pagination.CursorInput]
	if !exists {
		return fmt.Errorf("pagination cursor input %q is not a structured input", pagination.CursorInput)
	}
	if cursorInput.Required {
		return fmt.Errorf("pagination cursor input %q must be optional", pagination.CursorInput)
	}
	if cursorInput.Source != InputSourceArgument && cursorInput.Source != InputSourceFlag {
		return fmt.Errorf("pagination cursor input %q must be a command argument or flag", pagination.CursorInput)
	}
	if cursorInput.ReferenceKind == "" {
		return fmt.Errorf("pagination cursor input %q must consume an opaque reference", pagination.CursorInput)
	}
	if err := validateOutputFieldName(pagination.CursorOutput.Name); err != nil {
		return fmt.Errorf("pagination cursor output: %w", err)
	}
	if pagination.CursorOutput.Name == "schema_version" || pagination.CursorOutput.Name == output.JSONEnvelope {
		return fmt.Errorf("pagination cursor output %q collides with top-level JSON metadata", pagination.CursorOutput.Name)
	}
	if pagination.CursorOutput.Type != OutputFieldTypeString {
		return fmt.Errorf("pagination cursor output %q must have string type", pagination.CursorOutput.Name)
	}
	if err := validateContractText("pagination cursor output description", pagination.CursorOutput.Description); err != nil {
		return err
	}
	if err := validateReferenceName(pagination.CursorOutput.ReferenceKind); err != nil {
		return fmt.Errorf("pagination cursor output %q reference kind: %w", pagination.CursorOutput.Name, err)
	}
	if cursorInput.ReferenceKind != pagination.CursorOutput.ReferenceKind {
		return fmt.Errorf("pagination cursor input and output must use the same reference kind")
	}
	if err := pagination.Completion.validate(); err != nil {
		return err
	}

	for name, input := range inputs {
		if name != pagination.CursorInput && input.ReferenceKind == cursorInput.ReferenceKind {
			return fmt.Errorf("pagination reference kind %q has an extra cursor input %q", cursorInput.ReferenceKind, name)
		}
	}
	for _, field := range output.Fields {
		if field.ReferenceKind == cursorInput.ReferenceKind {
			return fmt.Errorf("pagination reference kind %q has an extra cursor output %q", cursorInput.ReferenceKind, field.Name)
		}
	}
	return nil
}

func requireAgentError(declared map[string]CommandError, code string, kind fault.Kind, retryable bool) error {
	contract, exists := declared[code]
	if !exists {
		return fmt.Errorf("agent error contract must declare runtime error %q", code)
	}
	if contract.Kind != kind || contract.Retryable != retryable {
		return fmt.Errorf("agent runtime error %q must declare kind %q and retryable=%t", code, kind, retryable)
	}
	return nil
}

func validateCapabilityID(value string) error {
	if value == "" || strings.Trim(value, ".") != value {
		return fmt.Errorf("agent capability ID is missing or invalid: %q", value)
	}
	parts := strings.Split(value, ".")
	if len(parts) < 2 {
		return fmt.Errorf("agent capability ID must contain lowercase dot-separated segments: %q", value)
	}
	for _, part := range parts {
		if err := validateReferenceName(part); err != nil {
			return fmt.Errorf("agent capability ID %q: %w", value, err)
		}
	}
	return nil
}

func validateInputName(input CommandInput) error {
	if input.Name == "" || len(input.Name) > 4096 || !utf8.ValidString(input.Name) ||
		strings.IndexFunc(input.Name, func(r rune) bool {
			return unicode.IsSpace(r) || isUnsafeContractRune(r)
		}) >= 0 {
		return fmt.Errorf("input name is missing or invalid: %q", input.Name)
	}
	switch input.Source {
	case InputSourceFlag:
		if !strings.HasPrefix(input.Name, "--") {
			return fmt.Errorf("flag input %q must be a long flag", input.Name)
		}
		if err := validateReferenceName(strings.TrimPrefix(input.Name, "--")); err != nil {
			return fmt.Errorf("flag input: %w", err)
		}
	case InputSourceArgument:
		if err := validateReferenceName(input.Name); err != nil {
			return fmt.Errorf("argument input: %w", err)
		}
	}
	return nil
}

type argumentSyntaxInput struct {
	Required      bool
	AllowedValues []string
	ValueSyntax   string
}

type argumentSyntaxToken struct {
	Value    string
	Optional bool
}

func parseArgumentSyntaxInputs(syntax string) (map[string]argumentSyntaxInput, error) {
	inputs := make(map[string]argumentSyntaxInput)
	rawTokens := strings.Fields(syntax)
	tokens := make([]argumentSyntaxToken, 0, len(rawTokens))
	inOptional := false
	for _, raw := range rawTokens {
		opens := strings.HasPrefix(raw, "[")
		closes := strings.HasSuffix(raw, "]")
		if opens {
			if inOptional {
				return nil, fmt.Errorf("argument syntax contains nested optional groups")
			}
			inOptional = true
		}
		if closes && !inOptional {
			return nil, fmt.Errorf("argument syntax contains an unmatched closing bracket")
		}
		value := strings.Trim(raw, "[]()")
		if value == "" {
			return nil, fmt.Errorf("argument syntax contains an empty token")
		}
		tokens = append(tokens, argumentSyntaxToken{Value: value, Optional: inOptional})
		if closes {
			inOptional = false
		}
	}
	if inOptional {
		return nil, fmt.Errorf("argument syntax contains an unclosed optional group")
	}

	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		if strings.HasPrefix(token.Value, "--") {
			parts := strings.SplitN(token.Value, "=", 2)
			name := parts[0]
			if err := validateInputName(CommandInput{Name: name, Source: InputSourceFlag}); err != nil {
				return nil, fmt.Errorf("argument syntax: %w", err)
			}
			valueSyntax := ""
			if len(parts) == 2 {
				valueSyntax = parts[1]
			} else if index+1 < len(tokens) && tokens[index+1].Optional == token.Optional && isArgumentValueSyntax(tokens[index+1].Value) {
				index++
				valueSyntax = tokens[index].Value
			}
			allowed, err := argumentSyntaxAllowedValues(valueSyntax)
			if err != nil {
				return nil, err
			}
			if _, exists := inputs[name]; exists {
				return nil, fmt.Errorf("argument syntax input %q is declared more than once", name)
			}
			inputs[name] = argumentSyntaxInput{Required: !token.Optional, AllowedValues: allowed, ValueSyntax: valueSyntax}
			continue
		}

		if strings.HasPrefix(token.Value, "<") && strings.HasSuffix(token.Value, ">") {
			name := strings.Trim(token.Value, "<>")
			if err := validateInputName(CommandInput{Name: name, Source: InputSourceArgument}); err != nil {
				return nil, fmt.Errorf("argument syntax: %w", err)
			}
			if _, exists := inputs[name]; exists {
				return nil, fmt.Errorf("argument syntax input %q is declared more than once", name)
			}
			inputs[name] = argumentSyntaxInput{Required: !token.Optional, AllowedValues: []string{}, ValueSyntax: token.Value}
			continue
		}

		if token.Optional && !strings.ContainsAny(token.Value, "|<>=") {
			if err := validateInputName(CommandInput{Name: token.Value, Source: InputSourceArgument}); err != nil {
				return nil, fmt.Errorf("argument syntax: %w", err)
			}
			if _, exists := inputs[token.Value]; exists {
				return nil, fmt.Errorf("argument syntax input %q is declared more than once", token.Value)
			}
			inputs[token.Value] = argumentSyntaxInput{Required: false, AllowedValues: []string{}, ValueSyntax: "<selector>"}
			continue
		}
		return nil, fmt.Errorf("argument syntax token %q is outside the supported grammar", token.Value)
	}
	return inputs, nil
}

func isArgumentValueSyntax(value string) bool {
	return (strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">")) || strings.Contains(value, "|")
}

func argumentSyntaxAllowedValues(value string) ([]string, error) {
	if value == "" || (strings.HasPrefix(value, "<") && strings.HasSuffix(value, ">")) {
		return []string{}, nil
	}
	values := strings.Split(value, "|")
	for _, candidate := range values {
		if err := validateContractText("argument syntax value", candidate); err != nil || strings.ContainsAny(candidate, "[]()<>|=") {
			return nil, fmt.Errorf("argument syntax value %q is invalid", candidate)
		}
	}
	return values, nil
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func validateContractText(label, value string) error {
	if value == "" || len(value) > 4096 || !utf8.ValidString(value) || strings.TrimSpace(value) != value ||
		strings.IndexFunc(value, isUnsafeContractRune) >= 0 {
		return fmt.Errorf("agent %s is missing or invalid", label)
	}
	return nil
}

func isUnsafeContractRune(r rune) bool {
	return unicode.Is(unicode.C, r) || r == '\u2028' || r == '\u2029'
}

// ProducedRefs derives the opaque references exposed by structured output.
func (s CommandSpec) ProducedRefs() []ProducedRef {
	references := make([]ProducedRef, 0, len(s.Agent.Output.Fields)+1)
	for _, field := range s.Agent.Output.Fields {
		if field.ReferenceKind != "" {
			references = append(references, ProducedRef{Kind: field.ReferenceKind, Field: field.Name})
		}
	}
	if pagination := s.Agent.Pagination; pagination != nil && pagination.CursorOutput.ReferenceKind != "" {
		references = append(references, ProducedRef{
			Kind:  pagination.CursorOutput.ReferenceKind,
			Field: pagination.CursorOutput.Name,
		})
	}
	return references
}

// ConsumedRefs derives the opaque references accepted by structured input.
func (s CommandSpec) ConsumedRefs() []ConsumedRef {
	references := make([]ConsumedRef, 0)
	for _, input := range s.Agent.Inputs {
		if input.ReferenceKind != "" {
			references = append(references, ConsumedRef{Kind: input.ReferenceKind, Argument: input.Name})
		}
	}
	return references
}

func validateCommandReferenceRole(command CommandSpec) error {
	produced := command.ProducedRefs()
	for _, reference := range produced {
		if err := validateReferenceName(reference.Kind); err != nil {
			return fmt.Errorf("produced reference kind: %w", err)
		}
		if err := validateOutputFieldName(reference.Field); err != nil {
			return fmt.Errorf("produced reference field: %w", err)
		}
	}

	consumed := command.ConsumedRefs()
	for _, reference := range consumed {
		if err := validateReferenceName(reference.Kind); err != nil {
			return fmt.Errorf("consumed reference kind: %w", err)
		}
	}
	if command.Effect != operation.EffectRead && command.Role != RoleAct {
		return fmt.Errorf("mutating commands must use the act role")
	}

	switch command.Role {
	case RoleUtility:
		if command.Agent.FixedTarget != nil {
			return fmt.Errorf("fixed targets may be declared only by act commands")
		}
		if len(produced) != 0 || len(consumed) != 0 {
			return fmt.Errorf("utility commands must not produce or consume references")
		}
	case RoleDiscover:
		if command.Agent.FixedTarget != nil {
			return fmt.Errorf("fixed targets may be declared only by act commands")
		}
		if command.Effect != operation.EffectRead {
			return fmt.Errorf("discover commands must have read effect")
		}
		if len(produced) == 0 {
			return fmt.Errorf("discover commands must produce at least one reference")
		}
	case RoleAct:
		if command.Agent.FixedTarget != nil {
			if len(produced) != 0 || len(consumed) != 0 {
				return fmt.Errorf("fixed-target act commands must not produce or consume opaque references")
			}
			return nil
		}
		if len(consumed) == 0 {
			return fmt.Errorf("act commands must consume at least one reference")
		}
		hasRequiredReference := false
		for _, input := range command.Agent.Inputs {
			if input.Required && input.ReferenceKind != "" {
				hasRequiredReference = true
				break
			}
		}
		if !hasRequiredReference {
			return fmt.Errorf("act commands must require at least one opaque reference")
		}
	}
	return nil
}

// validateReferenceReachability rejects closed reference cycles. A kind is
// reachable only when some producer can run after all of its required opaque
// inputs are themselves reachable. Optional inputs, including a first-page
// cursor, do not prevent a command from seeding a workflow.
func validateReferenceReachability(commands []CommandSpec) error {
	reachable := reachableReferenceKinds(commands)

	for _, command := range commands {
		for _, produced := range command.ProducedRefs() {
			if _, exists := reachable[produced.Kind]; !exists {
				return fmt.Errorf("reference kind %q is trapped in a closed required-reference cycle", produced.Kind)
			}
		}
	}
	return nil
}

func reachableReferenceKinds(commands []CommandSpec) map[string]struct{} {
	reachable := make(map[string]struct{})
	for {
		progress := false
		for _, command := range commands {
			ready := true
			for _, input := range command.Agent.Inputs {
				if !input.Required || input.ReferenceKind == "" {
					continue
				}
				if _, exists := reachable[input.ReferenceKind]; !exists {
					ready = false
					break
				}
			}
			if !ready {
				continue
			}
			for _, produced := range command.ProducedRefs() {
				if _, exists := reachable[produced.Kind]; exists {
					continue
				}
				reachable[produced.Kind] = struct{}{}
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return reachable
}

func validateReferenceName(value string) error {
	if value == "" {
		return fmt.Errorf("reference name is empty")
	}
	for index, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case index > 0 && r >= '0' && r <= '9':
		case index > 0 && r == '-':
		default:
			return fmt.Errorf("reference name is invalid: %q", value)
		}
	}
	return nil
}

func validateOutputFieldName(value string) error {
	if value == "" {
		return fmt.Errorf("output field name is empty")
	}
	for index, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case index > 0 && r >= '0' && r <= '9':
		case index > 0 && (r == '-' || r == '_'):
		default:
			return fmt.Errorf("output field name is invalid: %q", value)
		}
	}
	return nil
}

// Commands returns a copy in the curated display order.
func (c Catalog) Commands() []CommandSpec {
	commands := make([]CommandSpec, len(c.commands))
	for index, command := range c.commands {
		commands[index] = cloneCommandSpec(command)
	}
	return commands
}

// ConfigurableCommands returns commands whose visibility may be selected by
// the tool-local command view, in curated catalog order.
func (c Catalog) ConfigurableCommands() []CommandSpec {
	commands := make([]CommandSpec, 0, len(c.commands))
	for _, command := range c.commands {
		if command.Configurable {
			commands = append(commands, cloneCommandSpec(command))
		}
	}
	return commands
}

// AlwaysCommands returns the command-view control plane in curated catalog
// order. These commands remain visible so a configured view can be inspected
// and repaired; they are not an authorization boundary.
func (c Catalog) AlwaysCommands() []CommandSpec {
	commands := make([]CommandSpec, 0, len(c.commands))
	for _, command := range c.commands {
		if !command.Configurable {
			commands = append(commands, cloneCommandSpec(command))
		}
	}
	return commands
}

// ActiveView derives the executable/help catalog from an explicit allowlist
// of configurable exact command paths. Unknown canonical paths are stale
// persisted selections: they are reported but do not enter the view. The
// returned catalog always follows the full catalog's curated order.
func (c Catalog) ActiveView(enabled []string) (Catalog, []string, error) {
	if err := c.Validate(); err != nil {
		return Catalog{}, nil, fmt.Errorf("full catalog: %w", err)
	}

	selected := make(map[string]struct{}, len(enabled))
	seen := make(map[string]struct{}, len(enabled))
	stale := make([]string, 0)
	for index, path := range enabled {
		if err := operation.ValidateCommandPath(path); err != nil {
			return Catalog{}, nil, fmt.Errorf("enabled command %d: %w", index, err)
		}
		if _, duplicate := seen[path]; duplicate {
			return Catalog{}, nil, fmt.Errorf("enabled command %q is duplicated", path)
		}
		seen[path] = struct{}{}

		command, known := c.Lookup(path)
		if !known {
			stale = append(stale, path)
			continue
		}
		if !command.Configurable {
			return Catalog{}, nil, fmt.Errorf("command %q is always enabled and cannot be selected", path)
		}
		selected[path] = struct{}{}
	}

	visible := make([]CommandSpec, 0, len(c.commands))
	for _, command := range c.commands {
		if !command.Configurable {
			visible = append(visible, command)
			continue
		}
		if _, enabled := selected[command.Path]; enabled {
			visible = append(visible, command)
		}
	}

	view := NewCatalog(visible...)
	if err := view.validateActiveView(c); err != nil {
		return Catalog{}, stale, err
	}
	return view, stale, nil
}

// validateActiveView enforces only dependencies needed by visible commands.
// Unlike full-catalog validation, a visible producer need not have a visible
// consumer because reducing action surface is a valid command-view choice.
func (c Catalog) validateActiveView(full Catalog) error {
	for _, command := range c.commands {
		if output := renderCommandHelp(command, c.commands); len(output) > maxExactHelpBytes {
			return fmt.Errorf("active command view command %q exact help exceeds %d encoded bytes", command.Path, maxExactHelpBytes)
		}
	}
	producedKinds := make(map[string]struct{})
	for _, command := range c.commands {
		for _, produced := range command.ProducedRefs() {
			producedKinds[produced.Kind] = struct{}{}
		}
	}
	reachable := reachableReferenceKinds(c.commands)
	for _, command := range c.commands {
		for _, input := range command.Agent.Inputs {
			if !input.Required || input.ReferenceKind == "" {
				continue
			}
			suggestion := producerSuggestion(full, input.ReferenceKind, reachable)
			if _, visible := producedKinds[input.ReferenceKind]; !visible {
				return fmt.Errorf(
					"active command %q input %q requires reference kind %q but has no visible producer%s",
					command.Path, input.Name, input.ReferenceKind, suggestion,
				)
			}
			if _, ready := reachable[input.ReferenceKind]; !ready {
				return fmt.Errorf(
					"active command %q input %q requires reachable reference kind %q%s",
					command.Path, input.Name, input.ReferenceKind, suggestion,
				)
			}
		}
	}
	if err := validateReferenceReachability(c.commands); err != nil {
		return fmt.Errorf("active command view: %w", err)
	}
	for _, command := range c.commands {
		for _, declaredError := range command.Agent.Errors {
			for _, action := range declaredError.NextActions {
				nextCommand, err := c.resolveRecoveryCommand(action.Command)
				if err != nil {
					return fmt.Errorf("active command view command %q error %q: %w", command.Path, declaredError.Code, err)
				}
				if declaredError.Code == "unclassified_mutation_outcome" && nextCommand.Effect != operation.EffectRead {
					return fmt.Errorf("active command view command %q error %q must point to a read-only reconciliation command", command.Path, declaredError.Code)
				}
			}
		}
	}
	return nil
}

func producerSuggestion(full Catalog, kind string, reachable map[string]struct{}) string {
	ready := make([]string, 0)
	all := make([]string, 0)
	for _, command := range full.commands {
		produces := false
		for _, produced := range command.ProducedRefs() {
			if produced.Kind == kind {
				produces = true
				break
			}
		}
		if !produces {
			continue
		}
		all = append(all, command.Path)
		if requiredReferencesReachable(command, reachable) {
			ready = append(ready, command.Path)
		}
	}
	candidates := ready
	if len(candidates) == 0 {
		candidates = all
	}
	if len(candidates) == 0 {
		return ""
	}
	quoted := make([]string, len(candidates))
	for index, path := range candidates {
		quoted[index] = fmt.Sprintf("%q", path)
	}
	if len(quoted) == 1 {
		return "; enable producer " + quoted[0]
	}
	return "; enable one producer: " + strings.Join(quoted, ", ")
}

func requiredReferencesReachable(command CommandSpec, reachable map[string]struct{}) bool {
	for _, input := range command.Agent.Inputs {
		if !input.Required || input.ReferenceKind == "" {
			continue
		}
		if _, exists := reachable[input.ReferenceKind]; !exists {
			return false
		}
	}
	return true
}

// Lookup finds one exact command path.
func (c Catalog) Lookup(path string) (CommandSpec, bool) {
	for _, command := range c.commands {
		if command.Path == path {
			return cloneCommandSpec(command), true
		}
	}
	return CommandSpec{}, false
}

// Match selects the longest catalog path that prefixes args.
func (c Catalog) Match(args []string) (CommandSpec, []string, bool) {
	var (
		matched      CommandSpec
		matchedWords int
	)
	for _, command := range c.commands {
		words := strings.Split(command.Path, " ")
		if len(words) <= matchedWords || len(words) > len(args) {
			continue
		}
		match := true
		for index := range words {
			if args[index] != words[index] {
				match = false
				break
			}
		}
		if match {
			matched = command
			matchedWords = len(words)
		}
	}
	if matchedWords == 0 {
		return CommandSpec{}, nil, false
	}
	return cloneCommandSpec(matched), args[matchedWords:], true
}

func cloneCommandSpec(command CommandSpec) CommandSpec {
	command.DeprecatedAliases = cloneSlice(command.DeprecatedAliases)
	command.Agent = cloneAgentContract(command.Agent)
	command.HumanRecipes = cloneSlice(command.HumanRecipes)
	for index := range command.HumanRecipes {
		command.HumanRecipes[index].Steps = cloneSlice(command.HumanRecipes[index].Steps)
	}
	command.HelpConstraints = cloneSlice(command.HelpConstraints)
	command.ExclusiveInputGroups = cloneSlice(command.ExclusiveInputGroups)
	for index := range command.ExclusiveInputGroups {
		command.ExclusiveInputGroups[index] = cloneSlice(command.ExclusiveInputGroups[index])
	}
	return command
}

func cloneAgentContract(contract AgentContract) AgentContract {
	contract.Inputs = cloneSlice(contract.Inputs)
	for index := range contract.Inputs {
		contract.Inputs[index].AllowedValues = cloneSlice(contract.Inputs[index].AllowedValues)
		contract.Inputs[index].DeprecatedAliases = cloneSlice(contract.Inputs[index].DeprecatedAliases)
	}
	contract.Output.Formats = cloneSlice(contract.Output.Formats)
	contract.Output.Fields = cloneSlice(contract.Output.Fields)
	if contract.Pagination != nil {
		pagination := *contract.Pagination
		contract.Pagination = &pagination
	}
	if contract.FixedTarget != nil {
		fixedTarget := *contract.FixedTarget
		contract.FixedTarget = &fixedTarget
	}
	contract.Prerequisites = cloneSlice(contract.Prerequisites)
	if contract.Authentication != nil {
		authentication := contract.Authentication.Clone()
		contract.Authentication = &authentication
	}
	contract.Errors = cloneSlice(contract.Errors)
	for index := range contract.Errors {
		contract.Errors[index].NextActions = cloneSlice(contract.Errors[index].NextActions)
	}
	if contract.Mutation != nil {
		mutation := *contract.Mutation
		mutation.TargetInputs = cloneSlice(mutation.TargetInputs)
		mutation.PreflightInputs = cloneSlice(mutation.PreflightInputs)
		contract.Mutation = &mutation
	}
	return contract
}

func cloneSlice[T any](values []T) []T {
	if values == nil {
		return nil
	}
	cloned := make([]T, len(values))
	copy(cloned, values)
	return cloned
}
