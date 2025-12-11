// Conditional template using Hono's html helper (via html-bundle.js)
// Esc and Raw are set as globals by the test runner

export function renderConditional(data) {
  const userClass = data.user.isAdmin ? 'admin' : 'user';
  const userRole = data.user.isAdmin ? 'Administrator' : 'Regular User';

  const adminMessage = data.user.isAdmin ? Esc`
    <div class="message warning">
      <strong>Admin Access:</strong> You have full system privileges.
    </div>
  ` : '';

  const notificationMessage = data.notifications > 0 ? Esc`
    <div class="message success">
      You have ${data.notifications} new notification${data.notifications > 1 ? 's' : ''}.
    </div>
  ` : Esc`
    <div class="message">
      No new notifications.
    </div>
  `;

  return Esc`
    <div class="user-profile">
      <h1>User Profile</h1>
      <p class="${userClass}">
        ${userRole}: ${data.user.name}
      </p>
      ${adminMessage}
      ${notificationMessage}
    </div>
  `;
}
