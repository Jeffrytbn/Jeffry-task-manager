import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { TaskService } from '../../../core/services/task.service';
import { TaskStatus } from '../../../shared/models/task.model';

@Component({
  selector: 'app-task-form',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule, RouterLink],
  templateUrl: './task-form.component.html',
  styleUrls: ['./task-form.component.css']
})
export class TaskFormComponent implements OnInit {
  form!: FormGroup;
  isEditMode = false;
  taskId: number | null = null;
  isLoading = false;       // loading task data for edit
  isSubmitting = false;    // submitting form
  errorMessage = '';
  successMessage = '';

  statusOptions: { value: TaskStatus; label: string }[] = [
    { value: 'pending',     label: 'Pending' },
    { value: 'in_progress', label: 'In Progress' },
    { value: 'done',        label: 'Done' }
  ];

  constructor(
    private fb: FormBuilder,
    private taskService: TaskService,
    private route: ActivatedRoute,
    private router: Router
  ) {}

  ngOnInit(): void {
    this.initForm();

    // Determine create vs edit from route params
    const idParam = this.route.snapshot.paramMap.get('id');
    if (idParam) {
      this.isEditMode = true;
      this.taskId = Number(idParam);
      this.loadTask(this.taskId);
    }
  }

  private initForm(): void {
    this.form = this.fb.group({
      title: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(255)]],
      description: [''],
      status: ['pending', [Validators.required]]
    });
  }

  private loadTask(id: number): void {
    this.isLoading = true;
    this.taskService.getById(id).subscribe({
      next: (task) => {
        this.form.patchValue({
          title: task.title,
          description: task.description,
          status: task.status
        });
        this.isLoading = false;
      },
      error: (err) => {
        this.errorMessage = err?.error?.message || 'Task not found.';
        this.isLoading = false;
      }
    });
  }

  onSubmit(): void {
    // Mark all fields as touched to show validation errors
    this.form.markAllAsTouched();
    if (this.form.invalid) return;

    this.isSubmitting = true;
    this.errorMessage = '';
    this.successMessage = '';

    const formValue = this.form.value;

    if (this.isEditMode && this.taskId) {
      // ── UPDATE ──────────────────────────────────────────────────────────
      this.taskService.update(this.taskId, formValue).subscribe({
        next: () => {
          this.successMessage = 'Task updated successfully!';
          this.isSubmitting = false;
          setTimeout(() => this.router.navigate(['/tasks']), 800);
        },
        error: (err) => {
          this.errorMessage = this.extractErrorMessage(err);
          this.isSubmitting = false;
        }
      });
    } else {
      // ── CREATE ──────────────────────────────────────────────────────────
      this.taskService.create(formValue).subscribe({
        next: () => {
          this.successMessage = 'Task created successfully!';
          this.isSubmitting = false;
          setTimeout(() => this.router.navigate(['/tasks']), 800);
        },
        error: (err) => {
          this.errorMessage = this.extractErrorMessage(err);
          this.isSubmitting = false;
        }
      });
    }
  }

  // ── Template helpers ────────────────────────────────────────────────────
  get f() {
    return this.form.controls;
  }

  isFieldInvalid(field: string): boolean {
    const control = this.form.get(field);
    return !!(control && control.invalid && control.touched);
  }

  /**
   * Extracts a user-friendly error message from the API error response.
   * Handles both string errors and structured validation error arrays.
   */
  private extractErrorMessage(err: any): string {
    const body = err?.error;
    if (!body) return 'An unexpected error occurred.';

    // If errors is a structured validation array, join the messages
    if (Array.isArray(body.errors)) {
      return body.errors.map((e: any) => e.message).join('. ');
    }

    return body.message || 'An unexpected error occurred.';
  }
}
