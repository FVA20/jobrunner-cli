package workflow

import (
	"os"
	"testing"
)

func TestParseWorkflow(t *testing.T) {
	// Crear workflow temporal
	content := `
name: Test Workflow
description: A test workflow

jobs:
  - name: job1
    image: alpine
    command: echo test
  
  - name: job2
    image: alpine
    command: echo test2
    depends_on:
      - job1
`

	tmpfile, err := os.CreateTemp("", "workflow-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	tmpfile.Close()

	// Parse workflow
	wf, err := ParseWorkflow(tmpfile.Name())
	if err != nil {
		t.Fatalf("Error parsing workflow: %v", err)
	}

	// Validaciones
	if wf.Name != "Test Workflow" {
		t.Errorf("Expected name 'Test Workflow', got '%s'", wf.Name)
	}

	if len(wf.Jobs) != 2 {
		t.Errorf("Expected 2 jobs, got %d", len(wf.Jobs))
	}

	if wf.Jobs[1].DependsOn[0] != "job1" {
		t.Errorf("Expected dependency on job1, got %v", wf.Jobs[1].DependsOn)
	}
}

func TestWorkflowValidation(t *testing.T) {
	tests := []struct {
		name        string
		workflow    Workflow
		shouldError bool
	}{
		{
			name: "valid workflow",
			workflow: Workflow{
				Name: "Valid",
				Jobs: []WorkflowJob{
					{Name: "job1", Image: "alpine", Command: "echo test"},
				},
			},
			shouldError: false,
		},
		{
			name: "missing name",
			workflow: Workflow{
				Jobs: []WorkflowJob{
					{Name: "job1", Image: "alpine", Command: "echo test"},
				},
			},
			shouldError: true,
		},
		{
			name: "no jobs",
			workflow: Workflow{
				Name: "No Jobs",
				Jobs: []WorkflowJob{},
			},
			shouldError: true,
		},
		{
			name: "missing image",
			workflow: Workflow{
				Name: "Missing Image",
				Jobs: []WorkflowJob{
					{Name: "job1", Command: "echo test"},
				},
			},
			shouldError: true,
		},
		{
			name: "invalid dependency",
			workflow: Workflow{
				Name: "Invalid Dep",
				Jobs: []WorkflowJob{
					{Name: "job1", Image: "alpine", Command: "echo test", DependsOn: []string{"nonexistent"}},
				},
			},
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.workflow.Validate()
			if tt.shouldError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

func TestGetExecutionOrder(t *testing.T) {
	wf := &Workflow{
		Name: "Test",
		Jobs: []WorkflowJob{
			{Name: "job1", Image: "alpine", Command: "test"},
			{Name: "job2", Image: "alpine", Command: "test", DependsOn: []string{"job1"}},
			{Name: "job3", Image: "alpine", Command: "test", DependsOn: []string{"job1"}},
			{Name: "job4", Image: "alpine", Command: "test", DependsOn: []string{"job2", "job3"}},
		},
	}

	order, err := wf.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Error getting execution order: %v", err)
	}

	// job1 debe estar en nivel 0
	if len(order[0]) != 1 || order[0][0].Name != "job1" {
		t.Error("job1 should be in level 0")
	}

	// job2 y job3 deben estar en nivel 1
	if len(order[1]) != 2 {
		t.Error("job2 and job3 should be in level 1")
	}

	// job4 debe estar en nivel 2
	if len(order[2]) != 1 || order[2][0].Name != "job4" {
		t.Error("job4 should be in level 2")
	}
}
