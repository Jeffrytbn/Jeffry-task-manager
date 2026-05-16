import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule, ReactiveFormsModule, FormBuilder, FormGroup, Validators } from '@angular/forms';
import { TaskService } from '../../../core/services/task.service';
import { Task, TaskStatus } from '../../../shared/models/task.model';

interface Toast {
  id: number;
  type: 'error' | 'success';
  message: string;
  removing?: boolean;
}

@Component({
  selector: 'app-task-list',
  standalone: true,
  imports: [CommonModule, FormsModule, ReactiveFormsModule],
  templateUrl: './task-list.component.html',
  styleUrls: ['./task-list.component.css']
})
export class TaskListComponent implements OnInit {
  tasks: Task[] = [];
  filteredTasks: Task[] = [];
  selectedFilter: TaskStatus | 'all' = 'all';
  isLoading = true;

  // Task form modal state
  showFormModal = false;
  isEditMode = false;
  editingTask: Task | null = null;
  taskForm!: FormGroup;
  isSubmitting = false;

  // Delete modal state
  showDeleteModal = false;
  taskToDelete: Task | null = null;
  isDeleting = false;

  // Toast notifications
  toasts: Toast[] = [];
  private toastCounter = 0;

  statusOptions: { value: TaskStatus; label: string }[] = [
    { value: 'pending', label: 'Pending' },
    { value: 'in_progress', label: 'In Progress' },
    { value: 'done', label: 'Done' }
  ];

  constructor(
    private taskService: TaskService,
    private fb: FormBuilder
  ) {}

  ngOnInit(): void {
    this.initForm();
    this.loadTasks();
  }

  // ── Form initialization ──────────────────────────────────────────────────

  private initForm(): void {
    this.taskForm = this.fb.group({
      title: ['', [Validators.required]],
      description: [''],
      status: ['pending', [Validators.required]]
    });
  }

  // ── Data loading ─────────────────────────────────────────────────────────

  loadTasks(): void {
    this.isLoading = true;

    this.taskService.getAll().subscribe({
      next: (tasks) => {
        this.tasks = tasks ?? [];
        this.applyFilter();
        this.isLoading = false;
      },
      error: () => {
        this.showToast('error', 'Gagal memuat data. Silakan coba lagi.');
        this.isLoading = false;
      }
    });
  }

  // ── Filtering ────────────────────────────────────────────────────────────

  applyFilter(): void {
    if (this.selectedFilter === 'all') {
      this.filteredTasks = [...this.tasks];
    } else {
      this.filteredTasks = this.tasks.filter((t) => t.status === this.selectedFilter);
    }
  }

  onFilterChange(status: TaskStatus | 'all'): void {
    this.selectedFilter = status;
    this.applyFilter();
  }

  getStatusLabel(status: string): string {
    const labels: Record<string, string> = {
      pending: 'Pending',
      in_progress: 'In Progress',
      done: 'Done'
    };
    return labels[status] ?? status;
  }

  getTaskCount(status: TaskStatus | 'all'): number {
    if (status === 'all') return this.tasks.length;
    return this.tasks.filter((t) => t.status === status).length;
  }

  // ── Form Modal ───────────────────────────────────────────────────────────

  openAddModal(): void {
    this.isEditMode = false;
    this.editingTask = null;
    this.taskForm.reset({ title: '', description: '', status: 'pending' });
    this.showFormModal = true;
  }

  openEditModal(task: Task): void {
    this.isEditMode = true;
    this.editingTask = task;
    this.taskForm.patchValue({
      title: task.title,
      description: task.description,
      status: task.status
    });
    this.taskForm.markAsUntouched();
    this.taskForm.markAsPristine();
    this.showFormModal = true;
  }

  closeFormModal(): void {
    this.showFormModal = false;
    this.editingTask = null;
    this.taskForm.reset();
  }

  onSubmitForm(): void {
    this.taskForm.markAllAsTouched();
    if (this.taskForm.invalid) return;

    this.isSubmitting = true;
    const formValue = this.taskForm.value;

    if (this.isEditMode && this.editingTask) {
      this.taskService.update(this.editingTask.id, formValue).subscribe({
        next: (updatedTask) => {
          const idx = this.tasks.findIndex((t) => t.id === this.editingTask!.id);
          if (idx !== -1) {
            this.tasks[idx] = updatedTask;
          }
          this.applyFilter();
          this.isSubmitting = false;
          this.closeFormModal();
          this.showToast('success', 'Task berhasil diperbarui.');
        },
        error: () => {
          this.isSubmitting = false;
          this.showToast('error', 'Gagal menyimpan task. Silakan coba lagi.');
        }
      });
    } else {
      this.taskService.create(formValue).subscribe({
        next: (newTask) => {
          this.tasks.unshift(newTask);
          this.applyFilter();
          this.isSubmitting = false;
          this.closeFormModal();
          this.showToast('success', 'Task berhasil ditambahkan.');
        },
        error: () => {
          this.isSubmitting = false;
          this.showToast('error', 'Gagal menyimpan task. Silakan coba lagi.');
        }
      });
    }
  }

  isFieldInvalid(field: string): boolean {
    const control = this.taskForm.get(field);
    return !!(control && control.invalid && control.touched);
  }

  // ── Delete flow ──────────────────────────────────────────────────────────

  confirmDelete(task: Task): void {
    this.taskToDelete = task;
    this.showDeleteModal = true;
  }

  cancelDelete(): void {
    this.showDeleteModal = false;
    this.taskToDelete = null;
  }

  executeDelete(): void {
    if (!this.taskToDelete) return;

    this.isDeleting = true;
    this.taskService.delete(this.taskToDelete.id).subscribe({
      next: () => {
        this.tasks = this.tasks.filter((t) => t.id !== this.taskToDelete!.id);
        this.applyFilter();
        this.showDeleteModal = false;
        this.taskToDelete = null;
        this.isDeleting = false;
        this.showToast('success', 'Task berhasil dihapus.');
      },
      error: () => {
        this.isDeleting = false;
        this.showDeleteModal = false;
        this.showToast('error', 'Gagal menghapus task. Silakan coba lagi.');
      }
    });
  }

  // ── Toast Notifications ──────────────────────────────────────────────────

  showToast(type: 'error' | 'success', message: string): void {
    const id = ++this.toastCounter;
    this.toasts.push({ id, type, message });

    // Auto-dismiss after 4s
    setTimeout(() => this.dismissToast(id), 4000);
  }

  dismissToast(id: number): void {
    const toast = this.toasts.find((t) => t.id === id);
    if (toast) {
      toast.removing = true;
      setTimeout(() => {
        this.toasts = this.toasts.filter((t) => t.id !== id);
      }, 300);
    }
  }
}
