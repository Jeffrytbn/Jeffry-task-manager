export interface Task {
  id: number;
  title: string;
  description: string;
  status: TaskStatus;
  created_at: string;
}

export type TaskStatus = 'pending' | 'in_progress' | 'done';

export interface CreateTaskRequest {
  title: string;
  description: string;
  status?: TaskStatus;
}

export interface UpdateTaskRequest {
  title?: string;
  description?: string;
  status?: TaskStatus;
}

/**
 * Standard API response envelope from the Go backend.
 * On success: { success: true, message, data }
 * On error:   { success: false, message, errors }
 */
export interface ApiResponse<T> {
  success: boolean;
  message: string;
  data: T;
  errors?: ValidationError[] | string;
}

export interface ValidationError {
  field: string;
  message: string;
}
