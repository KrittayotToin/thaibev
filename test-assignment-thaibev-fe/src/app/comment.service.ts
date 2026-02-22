import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

export interface Comment {
  author: string;
  message: string;
}

@Injectable({ providedIn: 'root' })
export class CommentService {
  private readonly apiUrl = 'http://localhost:8080/comments';

  constructor(private readonly http: HttpClient) {}

  getComments(): Observable<Comment[]> {
    return this.http.get<Comment[]>(this.apiUrl);
  }

  addComment(comment: Comment): Observable<Comment> {
    return this.http.post<Comment>(this.apiUrl, comment);
  }
}
