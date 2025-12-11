// Nested template using Hono's html helper (via html-bundle.js)
// Esc and Raw are set as globals by the test runner

const renderComment = (comment) => Esc`
  <div class="comment">
    <div class="comment-author">${comment.author}</div>
    <div class="comment-text">${comment.text}</div>
    <div class="comment-date">${comment.date}</div>
  </div>
`;

const renderPost = (post) => {
  // Hono's html helper handles arrays of HtmlEscapedString correctly
  const commentsHtml = post.comments.map(comment => renderComment(comment));

  return Esc`
    <article class="post">
      <h2>${post.title}</h2>
      <div class="post-meta">
        By ${post.author} on ${post.date}
      </div>
      <div class="post-content">
        ${post.content}
      </div>
      <div class="comments">
        <h3>Comments (${post.comments.length})</h3>
        ${commentsHtml}
      </div>
    </article>
  `;
};

export function renderNested(data) {
  // Hono's html helper handles arrays of HtmlEscapedString correctly
  const postsHtml = data.posts.map(post => renderPost(post));

  return Esc`
    <div class="blog">
      <h1>${data.heading}</h1>
      ${postsHtml}
    </div>
  `;
}
