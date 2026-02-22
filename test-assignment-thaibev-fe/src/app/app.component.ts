import { Component } from '@angular/core';
import { FeedComponent } from './feed.component';

@Component({
  selector: 'app-root',
  imports: [FeedComponent],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css'
})
export class AppComponent {
}
