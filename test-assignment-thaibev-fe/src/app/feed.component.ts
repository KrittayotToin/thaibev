import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Comment, CommentService } from './comment.service';

@Component({
  selector: 'app-feed',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './feed.component.html',
  styleUrl: './feed.component.css'
})
export class FeedComponent implements OnInit {
  comments: Comment[] = [];
  newCommentText = '';

  constructor(private readonly commentService: CommentService) {}

  ngOnInit(): void {
    this.commentService.getComments().subscribe((data) => {
      this.comments = data;
    });
  }

  onEnter(): void {
    if (!this.newCommentText.trim()) {
      return;
    }

    const newComment: Comment = {
      author: 'Blend 285',
      message: this.newCommentText
    };

    this.commentService.addComment(newComment).subscribe(() => {
      this.comments.push(newComment);
      this.newCommentText = '';
    });
  }
}
