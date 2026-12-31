// Package scaffold implements all Opala Consultoria code and spec generators:
// projects, MVVM web features, Clean Architecture API modules, sprints, ADRs,
// and LGPD-gated case studies.
package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mrpunkdasilva/fulgur-cli/internal/workspace"
)

// ProjectOptions configures NewProject scaffolding.
type ProjectOptions struct {
	Root        string `json:"root"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	WebStack    string `json:"web"`
	MobileStack string `json:"mobile"`
	APIStack    string `json:"api"`
	Ticket      string `json:"ticket"`
	Goal        string `json:"goal"`
	TargetDir   string `json:"targetDir,omitempty"`
	DryRun      bool   `json:"dryRun,omitempty"`
}

// FeatureOptions configures NewFeature scaffolding.
type FeatureOptions struct {
	TargetDir     string `json:"target"`
	Name          string `json:"name"`
	WithComponent bool   `json:"withComponent"`
	WithData      bool   `json:"withData"`
	WithUtils     bool   `json:"withUtils"`
	DryRun        bool   `json:"dryRun,omitempty"`
}

// APIOptions configures NewAPIModule scaffolding.
type APIOptions struct {
	TargetDir string `json:"target"`
	Name      string `json:"name"`
	Mode      string `json:"mode"` // "next" | "generic"
	DryRun    bool   `json:"dryRun,omitempty"`
}

// SprintOptions configures NewSprint scaffolding.
type SprintOptions struct {
	ProjectDir string `json:"project"`
	Goal       string `json:"goal"`
	Days       int    `json:"days"`
	DryRun     bool   `json:"dryRun,omitempty"`
}

// ADROptions configures NewADR scaffolding.
type ADROptions struct {
	ProjectDir string `json:"project"`
	Title      string `json:"title"`
	Story      string `json:"story"`
	DryRun     bool   `json:"dryRun,omitempty"`
}

// CaseStudyOptions configures NewCaseStudy scaffolding.
type CaseStudyOptions struct {
	ProjectDir string `json:"project"`
	Title      string `json:"title"`
	DryRun     bool   `json:"dryRun,omitempty"`
}

var (
	sprintFileRe = regexp.MustCompile(`^sprint-([0-9]+)\.md$`)
	adrFileRe    = regexp.MustCompile(`^adr-([0-9]+)-.*\.md$`)
)

// NewProject scaffolds a new client project from projects/_template.
func NewProject(opts ProjectOptions) (string, error) {
	if opts.Slug == "" || opts.Name == "" {
		return "", errors.New("slug and name are required")
	}
	if !workspace.IsKebabCase(opts.Slug) {
		return "", errors.New("slug must contain only lowercase letters, numbers, and hyphens")
	}
	if opts.WebStack == "" {
		opts.WebStack = "next"
	}
	if opts.MobileStack == "" {
		opts.MobileStack = "none"
	}
	if opts.APIStack == "" {
		opts.APIStack = "next"
	}
	if opts.Ticket == "" {
		opts.Ticket = "[to confirm]"
	}
	if opts.Goal == "" {
		opts.Goal = "[to confirm]"
	}

	parent := opts.TargetDir
	if parent == "" {
		parent = filepath.Join(opts.Root, "projects")
	}
	dest := filepath.Join(parent, opts.Slug)
	if _, err := os.Stat(dest); err == nil {
		return "", fmt.Errorf("destination already exists: %s", dest)
	}
	if opts.DryRun {
		return dest, nil
	}

	templateDir := filepath.Join(opts.Root, "projects", "_template")
	if err := copyDir(templateDir, dest); err != nil {
		return "", err
	}

	if opts.WebStack == "none" {
		_ = os.RemoveAll(filepath.Join(dest, "web"))
	}
	if opts.MobileStack == "none" {
		_ = os.RemoveAll(filepath.Join(dest, "mobile"))
	}
	if opts.APIStack == "none" || opts.APIStack == "next" {
		_ = os.RemoveAll(filepath.Join(dest, "api"))
	}

	today := time.Now().Format("2006-01-02")
	replacements := map[string]string{
		"<Project Name>":   opts.Name,
		"<client-slug>":    opts.Slug,
		"YYYY-MM-DD":       today,
		"__WEB_STACK__":    webLabel(opts.WebStack),
		"__MOBILE_STACK__": mobileLabel(opts.MobileStack),
		"__API_STACK__":    apiLabel(opts.APIStack),
		"__TICKET_BRL__":   opts.Ticket,
		"__PRIMARY_GOAL__": opts.Goal,
	}

	err := filepath.WalkDir(dest, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".md" && ext != ".example" && ext != "" && d.Name() != "Makefile" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		updated := string(data)
		for oldVal, newVal := range replacements {
			updated = strings.ReplaceAll(updated, oldVal, newVal)
		}
		if updated != string(data) {
			return os.WriteFile(path, []byte(updated), 0o644)
		}
		return nil
	})
	return dest, err
}

// NewFeature scaffolds a Duo-style MVVM feature strictly using @opalacorp/ametista.
func NewFeature(opts FeatureOptions) (string, error) {
	if opts.TargetDir == "" || opts.Name == "" {
		return "", errors.New("target and name are required")
	}
	if !workspace.IsKebabCase(opts.Name) {
		return "", errors.New("name must be kebab-case (lowercase letters, numbers, hyphens)")
	}
	dest := filepath.Join(opts.TargetDir, opts.Name)
	if _, err := os.Stat(dest); err == nil {
		return "", fmt.Errorf("destination already exists: %s", dest)
	}
	if opts.DryRun {
		return dest, nil
	}

	pascal := workspace.ToPascalCase(opts.Name)
	files := map[string]string{
		filepath.Join(dest, "types", opts.Name+".types.ts"): fmt.Sprintf(`export type %sViewKey = "loading" | "view";

export interface %sLoadingViewProps {
  title: string;
}

export interface %sViewProps {
  title: string;
  description: string;
}

export type %sPageResult =
  | { view: "loading"; props: %sLoadingViewProps }
  | { view: "view"; props: %sViewProps };
`, pascal, pascal, pascal, pascal, pascal, pascal),

		filepath.Join(dest, "hooks", "use-"+opts.Name, "use-"+opts.Name+".hook.ts"): fmt.Sprintf(`"use client";

import { useState } from "react";

export function use%s() {
  const [isLoading, setIsLoading] = useState(false);

  return {
    isLoading,
    setIsLoading,
  };
}
`, pascal),

		filepath.Join(dest, "hooks", "use-"+opts.Name+"-page", "use-"+opts.Name+"-page.hook.tsx"): fmt.Sprintf(`"use client";

import { use%s } from "../use-%s/use-%s.hook";
import type { %sPageResult } from "../../types/%s.types";

export function use%sPage(): %sPageResult {
  const { isLoading } = use%s();

  if (isLoading) {
    return {
      view: "loading",
      props: { title: "%s" },
    };
  }

  return {
    view: "view",
    props: {
      title: "%s",
      description: "Replace with i18n copy from spec/marketing/.",
    },
  };
}
`, pascal, opts.Name, opts.Name, pascal, opts.Name, pascal, pascal, pascal, pascal, pascal),

		filepath.Join(dest, "views", opts.Name+"-loading", opts.Name+"-loading.view.tsx"): fmt.Sprintf(`import { Container, Heading, Stack, Text } from "@opalacorp/ametista";
import type { %sLoadingViewProps } from "../../types/%s.types";

export function %sLoadingView({ title }: %sLoadingViewProps) {
  return (
    <Container>
      <Stack role="status" aria-busy="true">
        <Heading>{title}</Heading>
        <Text>Loading...</Text>
      </Stack>
    </Container>
  );
}
`, pascal, opts.Name, pascal, pascal),

		filepath.Join(dest, "views", opts.Name+"-view", opts.Name+"-view.view.tsx"): fmt.Sprintf(`import { Container, Heading, Stack, Text } from "@opalacorp/ametista";
import type { %sViewProps } from "../../types/%s.types";

export function %sView({ title, description }: %sViewProps) {
  return (
    <Container>
      <Stack>
        <Heading>{title}</Heading>
        <Text>{description}</Text>
      </Stack>
    </Container>
  );
}
`, pascal, opts.Name, pascal, pascal),

		filepath.Join(dest, "page.tsx"): fmt.Sprintf(`"use client";

import { use%sPage } from "./hooks/use-%s-page/use-%s-page.hook";
import { %sLoadingView } from "./views/%s-loading/%s-loading.view";
import { %sView } from "./views/%s-view/%s-view.view";

export default function %sPage() {
  const result = use%sPage();

  switch (result.view) {
    case "loading":
      return <%sLoadingView {...result.props} />;
    case "view":
      return <%sView {...result.props} />;
  }
}
`, pascal, opts.Name, opts.Name, pascal, opts.Name, opts.Name, pascal, opts.Name, opts.Name, pascal, pascal, pascal, pascal),

		filepath.Join(dest, "loading.tsx"): fmt.Sprintf(`import { %sLoadingView } from "./views/%s-loading/%s-loading.view";

export default function %sLoading() {
  return <%sLoadingView title="%s" />;
}
`, pascal, opts.Name, opts.Name, pascal, pascal, pascal),
	}

	if opts.WithComponent {
		files[filepath.Join(dest, "components", opts.Name+"-card", opts.Name+"-card.component.tsx")] = fmt.Sprintf(`import { Box, Heading, Stack, Text } from "@opalacorp/ametista";

export interface %sCardProps {
  title: string;
  summary: string;
}

export function %sCard({ title, summary }: %sCardProps) {
  return (
    <Box>
      <Stack>
        <Heading>{title}</Heading>
        <Text>{summary}</Text>
      </Stack>
    </Box>
  );
}
`, pascal, pascal, pascal)
	}

	if opts.WithData {
		files[filepath.Join(dest, "data", opts.Name+"-presets", opts.Name+"-presets.data.ts")] = fmt.Sprintf("export const %s_PRESETS = [] as const;\n", pascal)
	}

	if opts.WithUtils {
		files[filepath.Join(dest, "utils", opts.Name+"-utils", opts.Name+"-utils.utils.ts")] = fmt.Sprintf(`export function format%sLabel(value: string): string {
  return value.trim();
}
`, pascal)
	}

	return dest, writeFiles(files)
}

// NewAPIModule scaffolds a Clean Architecture API resource module.
func NewAPIModule(opts APIOptions) (string, error) {
	if opts.TargetDir == "" || opts.Name == "" {
		return "", errors.New("target and name are required")
	}
	if !workspace.IsKebabCase(opts.Name) {
		return "", errors.New("name must be kebab-case (lowercase letters, numbers, hyphens)")
	}
	if opts.Mode == "" {
		opts.Mode = "next"
	}
	dest := filepath.Join(opts.TargetDir, opts.Name)
	if _, err := os.Stat(dest); err == nil {
		return "", fmt.Errorf("destination already exists: %s", dest)
	}
	if opts.DryRun {
		return dest, nil
	}

	pascal := workspace.ToPascalCase(opts.Name)
	files := map[string]string{
		filepath.Join(dest, "domain", "types", opts.Name+".types.ts"): fmt.Sprintf(`export interface %sEntity {
  id: string;
  createdAt: Date;
  updatedAt: Date;
}

export interface %sDomain {
  id: string;
  createdAt: string;
  updatedAt: string;
}
`, pascal, pascal),

		filepath.Join(dest, "domain", "dto", opts.Name+"-request.dto.ts"): fmt.Sprintf(`export interface Create%sRequestDto {
  // Define validated input fields here
  label: string;
}
`, pascal),

		filepath.Join(dest, "domain", "dto", opts.Name+"-response.dto.ts"): fmt.Sprintf(`import type { %sDomain } from "../types/%s.types";

export interface %sResponseDto {
  data: %sDomain;
}

export interface ApiErrorDto {
  error: {
    code: string;
    message: string;
    details?: unknown[];
  };
}
`, pascal, opts.Name, pascal, pascal),

		filepath.Join(dest, "domain", "strategies", opts.Name+".strategy.ts"): fmt.Sprintf(`import type { Create%sRequestDto } from "../dto/%s-request.dto";

export interface ValidationResult<T> {
  success: boolean;
  data?: T;
  error?: string;
}

export interface ValidationStrategy<T> {
  validate(input: unknown): ValidationResult<T>;
}

export class Create%sStrategy implements ValidationStrategy<Create%sRequestDto> {
  validate(input: unknown): ValidationResult<Create%sRequestDto> {
    if (!input || typeof input !== "object") {
      return { success: false, error: "Invalid request payload." };
    }
    const label = (input as Record<string, unknown>).label;
    if (typeof label !== "string" || label.trim().length < 2) {
      return { success: false, error: "Field 'label' must be a non-empty string." };
    }
    return { success: true, data: { label: label.trim() } };
  }
}

export function validateWithStrategy<T>(
  strategy: ValidationStrategy<T>,
  input: unknown,
): ValidationResult<T> {
  return strategy.validate(input);
}
`, pascal, opts.Name, pascal, pascal, pascal),

		filepath.Join(dest, "infra", "mappers", opts.Name+".mapper.ts"): fmt.Sprintf(`import type { %sDomain, %sEntity } from "../../domain/types/%s.types";

// Explicit allowlist mapping to prevent leaking internal fields (LGPD hygiene).
export function to%sDomain(entity: %sEntity): %sDomain {
  return {
    id: entity.id,
    createdAt: entity.createdAt.toISOString(),
    updatedAt: entity.updatedAt.toISOString(),
  };
}
`, pascal, pascal, opts.Name, pascal, pascal, pascal),

		filepath.Join(dest, "infra", "repositories", opts.Name+".repository.ts"): fmt.Sprintf(`import type { Create%sRequestDto } from "../../domain/dto/%s-request.dto";
import type { %sEntity } from "../../domain/types/%s.types";

export async function find%sById(_id: string): Promise<%sEntity | null> {
  // Replace with parameterized ORM/DB query.
  return null;
}

export async function create%sRecord(
  _input: Create%sRequestDto,
): Promise<%sEntity> {
  // Replace with persistent insert returning created entity.
  const now = new Date();
  return {
    id: crypto.randomUUID(),
    createdAt: now,
    updatedAt: now,
  };
}
`, pascal, opts.Name, pascal, opts.Name, pascal, pascal, pascal, pascal, pascal),

		filepath.Join(dest, "application", "use-cases", opts.Name+".service.ts"): fmt.Sprintf(`import type { Create%sRequestDto } from "../../domain/dto/%s-request.dto";
import type { %sDomain } from "../../domain/types/%s.types";
import { to%sDomain } from "../../infra/mappers/%s.mapper";
import {
  create%sRecord,
  find%sById,
} from "../../infra/repositories/%s.repository";

export async function get%s(id: string): Promise<%sDomain | null> {
  const entity = await find%sById(id);
  return entity ? to%sDomain(entity) : null;
}

export async function create%s(
  input: Create%sRequestDto,
): Promise<%sDomain> {
  const entity = await create%sRecord(input);
  return to%sDomain(entity);
}
`, pascal, opts.Name, pascal, opts.Name, pascal, opts.Name, pascal, pascal, opts.Name, pascal, pascal, pascal, pascal, pascal, pascal, pascal, pascal, pascal),

		filepath.Join(dest, "application", "controllers", opts.Name+".controller.ts"): fmt.Sprintf(`import {
  Create%sStrategy,
  validateWithStrategy,
} from "../../domain/strategies/%s.strategy";
import { create%s, get%s } from "../use-cases/%s.service";

const create%sStrategy = new Create%sStrategy();

export async function get%sController(id: string | null) {
  if (!id) {
    return {
      status: 400 as const,
      body: { error: { code: "INVALID_ID", message: "Missing resource id." } },
    };
  }

  const item = await get%s(id);
  if (!item) {
    return {
      status: 404 as const,
      body: { error: { code: "NOT_FOUND", message: "%s not found." } },
    };
  }

  return { status: 200 as const, body: { data: item } };
}

export async function create%sController(body: unknown) {
  // Add auth/authorization check here before mutating data.
  const validation = validateWithStrategy(create%sStrategy, body);
  if (!validation.success || !validation.data) {
    return {
      status: 400 as const,
      body: {
        error: {
          code: "VALIDATION_ERROR",
          message: validation.error ?? "Invalid request payload.",
        },
      },
    };
  }

  const created = await create%s(validation.data);
  return { status: 201 as const, body: { data: created } };
}
`, pascal, opts.Name, pascal, pascal, opts.Name, pascal, pascal, pascal, pascal, pascal, pascal, pascal, pascal),
	}

	if opts.Mode == "next" {
		files[filepath.Join(dest, "route.ts")] = fmt.Sprintf(`import { NextRequest, NextResponse } from "next/server";
import {
  create%sController,
  get%sController,
} from "./application/controllers/%s.controller";

export async function GET(request: NextRequest) {
  const id = request.nextUrl.searchParams.get("id");
  const result = await get%sController(id);
  return NextResponse.json(result.body, { status: result.status });
}

export async function POST(request: NextRequest) {
  let body: unknown = null;
  try {
    body = await request.json();
  } catch {
    return NextResponse.json(
      { error: { code: "INVALID_JSON", message: "Request body must be valid JSON." } },
      { status: 400 },
    );
  }
  const result = await create%sController(body);
  return NextResponse.json(result.body, { status: result.status });
}
`, pascal, pascal, opts.Name, pascal, pascal)
	}

	return dest, writeFiles(files)
}

// NewSprint creates the next numbered sprint-XX.md and matching retro-XX.md.
func NewSprint(opts SprintOptions) (sprintFile, retroFile string, err error) {
	if !isDir(opts.ProjectDir) {
		return "", "", fmt.Errorf("valid project directory is required: %s", opts.ProjectDir)
	}
	if opts.Goal == "" {
		opts.Goal = "[Single sentence tied to measurable client value]"
	}
	if opts.Days <= 0 {
		opts.Days = 7
	}

	sprintsDir := filepath.Join(opts.ProjectDir, "spec", "scrum", "sprints")
	retrosDir := filepath.Join(opts.ProjectDir, "spec", "scrum", "retros")
	nextNum := maxNumberedFile(sprintsDir, sprintFileRe) + 1
	pad := fmt.Sprintf("%02d", nextNum)
	sprintFile = filepath.Join(sprintsDir, fmt.Sprintf("sprint-%s.md", pad))
	retroFile = filepath.Join(retrosDir, fmt.Sprintf("retro-%s.md", pad))
	if opts.DryRun {
		return sprintFile, retroFile, nil
	}
	if err := os.MkdirAll(sprintsDir, 0o755); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(retrosDir, 0o755); err != nil {
		return "", "", err
	}

	now := time.Now()
	startDate := now.Format("2006-01-02")
	endDate := now.AddDate(0, 0, opts.Days).Format("2006-01-02")
	projectName := filepath.Base(opts.ProjectDir)

	sprintContent := fmt.Sprintf(`# Sprint %s — %s

- **Dates**: %s to %s
- **Sprint Goal**: %s
- **Carryover Retro Actions**: [Review previous retro-*.md]

## Committed Stories (DoR Verified)

| ID | Story | Tier | Status | Ametista Audit (`+"`web/`"+`) | Owner |
| :--- | :--- | :--- | :--- | :--- | :--- |
| US-XX | [Title] | MVP-Cash | To Do | Verified / Gap / N/A | [role] |

## Task Breakdown by Front

- **Backend (`+"`api/`"+` or `+"`web/`"+`)**:
  - [ ] ...
- **Frontend (`+"`web/`"+` — Ametista-only, MVVM, zero raw `+"`<div>`"+`)**:
  - [ ] ...
- **Mobile (`+"`mobile/`"+`)**:
  - [ ] ...
- **Design & Copy (`+"`spec/design/`"+`, `+"`spec/marketing/`"+`)**:
  - [ ] ...
- **QA (`+"`spec/qa/`"+`)**:
  - [ ] ...

## Ship-to-Cash Gate

- [ ] `+"`make pr-check`"+` passes (Ametista + secrets).
- [ ] `+"`spec/qa/release-checklist.md`"+` completed for releasable increment.
- [ ] Client demo recorded/presented and billing status updated.

## Publish-to-Influence Gate

- [ ] One reusable asset, ADR insight, or verified metric added to `+"`spec/growth/authority-and-case-study.md`"+`.
- [ ] LGPD publication clearance / anonymization confirmed before posting.

## Blockers, Ametista Gaps & `+"`[to confirm]`"+` Items

| ID | Type | Description | Escalated To / Message Sent | Status |
| :--- | :--- | :--- | :--- | :--- |
| B-01 | Ametista / Contract / Info | [none yet] | — | Open |
`, pad, projectName, startDate, endDate, opts.Goal)

	retroContent := fmt.Sprintf(`# Retrospective — Sprint %s (%s)

- **Date**: %s
- **Sprint Metrics**: Committed `+"`X`"+` | Completed `+"`Y`"+` | Reopened Bugs `+"`Z`"+` | Ametista Blocks `+"`N`"+`

## What Worked Well

- ...

## What Slowed Us Down or Caused Rework

- ...

## Action Items for Next Sprint (1–3 max)

| Action | Owner | Target Date | Verification Signal |
| :--- | :--- | :--- | :--- |
| ... | [role] | %s | ... |
`, pad, projectName, endDate, endDate)

	if err := writeFiles(map[string]string{sprintFile: sprintContent, retroFile: retroContent}); err != nil {
		return "", "", err
	}
	return sprintFile, retroFile, nil
}

// NewADR creates the next numbered ADR file in <project>/spec/architecture/.
func NewADR(opts ADROptions) (string, error) {
	if !isDir(opts.ProjectDir) || opts.Title == "" {
		return "", errors.New("valid project directory and title are required")
	}
	if opts.Story == "" {
		opts.Story = "[to confirm]"
	}

	archDir := filepath.Join(opts.ProjectDir, "spec", "architecture")
	nextNum := maxNumberedFile(archDir, adrFileRe) + 1
	pad := fmt.Sprintf("%03d", nextNum)
	slug := workspace.Slugify(opts.Title)
	today := time.Now().Format("2006-01-02")
	adrFile := filepath.Join(archDir, fmt.Sprintf("adr-%s-%s.md", pad, slug))
	if opts.DryRun {
		return adrFile, nil
	}
	if err := os.MkdirAll(archDir, 0o755); err != nil {
		return "", err
	}

	content := fmt.Sprintf(`# ADR-%s — %s

- **Date**: %s
- **Status**: Proposed | Accepted | Deprecated | Superseded
- **Deciders**: [architect / user]
- **Linked Stories**: %s

## Context

<Problem statement, constraints, real manifests inspected, and why a decision is needed now.>

## Decision

<Clear, unambiguous technical decision.>

## Alternatives Considered

| Option | Pros | Cons | Why Rejected |
| :--- | :--- | :--- | :--- |
| ... | ... | ... | ... |

## Consequences

- **Positive**: ...
- **Trade-offs / Risks**: ...
- **Removal / Review Trigger**: ...
`, pad, opts.Title, today, opts.Story)

	if err := os.WriteFile(adrFile, []byte(content), 0o644); err != nil {
		return "", err
	}
	return adrFile, nil
}

// NewCaseStudy creates a dated, LGPD-gated case study draft in <project>/spec/growth/.
func NewCaseStudy(opts CaseStudyOptions) (string, error) {
	if !isDir(opts.ProjectDir) {
		return "", fmt.Errorf("valid project directory is required: %s", opts.ProjectDir)
	}
	projectName := filepath.Base(opts.ProjectDir)
	today := time.Now().Format("2006-01-02")
	growthDir := filepath.Join(opts.ProjectDir, "spec", "growth")
	outFile := filepath.Join(growthDir, fmt.Sprintf("case-study-%s.md", today))
	if opts.DryRun {
		return outFile, nil
	}
	if err := os.MkdirAll(growthDir, 0o755); err != nil {
		return "", err
	}

	headline := opts.Title
	if headline == "" {
		headline = fmt.Sprintf("How %s shipped a production MVP with @opalacorp/ametista", projectName)
	}
	content := fmt.Sprintf(`# Case Study Draft — %s

- **Project**: `+"`%s`"+` (web: `+"`%s`"+`, mobile: `+"`%s`"+`, api: `+"`%s`"+`)
- **Date**: %s
- **Publication Clearance**: `+"`[ ] Named (written client OK)`"+` | `+"`[ ] Anonymized`"+` | `+"`[ ] Internal only`"+`

## 1. Story Arc (Facts Only)

- **Context & Pain**: `+"`[to confirm — real business problem before launch]`"+`
- **Constraints**: MVP scope, ticket band, timeline, LGPD compliance, solo-dev speed.
- **Technical Solution**:
  - Architecture: Duo-style MVVM + Clean Architecture APIs.
  - UI System: `+"`@opalacorp/ametista`"+` (zero custom duplicate primitives).
- **Verified Outcome / Metrics**: `+"`[to confirm — add source & date]`"+`
- **Key Lesson Worth Sharing**: [1 sharp engineering or business insight]

## 2. 1-to-4 Content Repurposing Pack

### LinkedIn Post (Business + Authority Angle)
- Hook: [1 crisp sentence naming the concrete problem & constraint]
- Body: [3 short bullets: decision, execution speed, real lesson]
- CTA: [consultative closing question or soft invite]

### X / Threads Breakdown (Technical Angle)
- Post 1: [hook + stack]
- Post 2: [why MVVM + @opalacorp/ametista cut delivery time]
- Post 3: [1 trade-off or ADR lesson]
- Post 4: [soft CTA / link when approved]

### Dev.to / Blog Technical Article Outline
- Problem & constraints
- Architecture diagram (MVVM + Clean Architecture)
- Ametista-only speed & governance wins
- Results & honest trade-offs

### 45–60s Short Video / Demo Script
- 0–5s: Hook (the pain in plain words)
- 5–35s: Live flow walkthrough (sanitized data only)
- 35–50s: Key engineering decision
- 50–60s: Outcome & CTA
`, headline, projectName, yesNo(isDir(filepath.Join(opts.ProjectDir, "web"))), yesNo(isDir(filepath.Join(opts.ProjectDir, "mobile"))), yesNo(isDir(filepath.Join(opts.ProjectDir, "api"))), today)

	if err := os.WriteFile(outFile, []byte(content), 0o644); err != nil {
		return "", err
	}
	return outFile, nil
}

func webLabel(stack string) string {
	switch stack {
	case "next":
		return "Next.js (App Router) + @opalacorp/ametista"
	case "vite":
		return "React + Vite + @opalacorp/ametista"
	case "astro":
		return "Astro + React + @opalacorp/ametista"
	case "none":
		return "N/A (removed)"
	default:
		return stack + " + @opalacorp/ametista"
	}
}

func mobileLabel(stack string) string {
	switch stack {
	case "flutter":
		return "Flutter (Dart)"
	case "rn":
		return "React Native / Expo (TypeScript)"
	case "none":
		return "N/A (removed)"
	default:
		return stack
	}
}

func apiLabel(stack string) string {
	switch stack {
	case "nest":
		return "NestJS (separate api/)"
	case "next":
		return "Next.js Route Handlers (inside web/)"
	case "node":
		return "Node.js / Fastify / Express (separate api/)"
	case "none":
		return "N/A"
	default:
		return stack
	}
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		mode := fs.FileMode(0o644)
		if err == nil {
			mode = info.Mode()
		}
		return os.WriteFile(target, data, mode)
	})
}

func writeFiles(files map[string]string) error {
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func maxNumberedFile(dir string, re *regexp.Regexp) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	maxVal := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := re.FindStringSubmatch(e.Name())
		if len(m) == 2 {
			if n, convErr := strconv.Atoi(m[1]); convErr == nil && n > maxVal {
				maxVal = n
			}
		}
	}
	return maxVal
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func yesNo(ok bool) string {
	if ok {
		return "yes"
	}
	return "no"
}
