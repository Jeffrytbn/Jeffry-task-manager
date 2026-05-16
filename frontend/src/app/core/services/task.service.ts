import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  Task,
  CreateTaskRequest,
  UpdateTaskRequest,
  ApiResponse
} from '../../shared/models/task.model';

@Injectable({
  providedIn: 'root'
})
export class TaskService {
  private readonly baseUrl = `${environment.apiUrl}/tasks`;

  constructor(private http: HttpClient) {}

  /**
   * GET /api/tasks — retrieve all tasks.
   */
  getAll(): Observable<Task[]> {
    return this.http
      .get<ApiResponse<Task[]>>(this.baseUrl)
      .pipe(map((res) => res.data));
  }

  /**
   * GET /api/tasks/:id — retrieve a single task.
   */
  getById(id: number): Observable<Task> {
    return this.http
      .get<ApiResponse<Task>>(`${this.baseUrl}/${id}`)
      .pipe(map((res) => res.data));
  }

  /**
   * POST /api/tasks — create a new task.
   */
  create(payload: CreateTaskRequest): Observable<Task> {
    return this.http
      .post<ApiResponse<Task>>(this.baseUrl, payload)
      .pipe(map((res) => res.data));
  }

  /**
   * PUT /api/tasks/:id — update an existing task.
   */
  update(id: number, payload: UpdateTaskRequest): Observable<Task> {
    return this.http
      .put<ApiResponse<Task>>(`${this.baseUrl}/${id}`, payload)
      .pipe(map((res) => res.data));
  }

  /**
   * DELETE /api/tasks/:id — delete a task.
   */
  delete(id: number): Observable<void> {
    return this.http
      .delete<ApiResponse<null>>(`${this.baseUrl}/${id}`)
      .pipe(map(() => void 0));
  }
}
