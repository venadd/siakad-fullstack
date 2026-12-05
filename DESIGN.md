# DESIGN.md
# SIAKAD Kedokteran — UI/UX Design Guidelines

## 1. Design Overview

Sistem Informasi Akademik (SIAKAD) Program Studi Kedokteran merupakan aplikasi web untuk mengelola aktivitas akademik mahasiswa, dosen, dan administrator akademik.

Desain antarmuka mengacu pada identitas visual website resmi Universitas Dian Nuswantoro (UDINUS).

Reference:
- Visual identity: UDINUS
- Primary color: Blue
- Secondary color: Yellow / Gold
- Background: White and light neutral
- Design direction: Modern, Professional, Clean, Academic

Reference image:
- Screenshot website UDINUS yang diberikan sebagai referensi visual proyek.

The application should communicate:
- Professionalism
- Academic credibility
- Simplicity
- Accessibility
- Consistency
- Ease of use

The interface must prioritize usability and information clarity rather than unnecessary visual decoration.

---

## 2. Design Principles

### 2.1 Clean and Professional

Use a clean interface with sufficient whitespace, clear visual hierarchy, and consistent spacing.

Avoid:
- Excessive gradients.
- Excessive shadows.
- Unnecessary animations.
- Too many decorative elements.
- Overly complicated dashboard layouts.

### 2.2 Consistency

All pages must follow a unified design system.

Maintain consistency in:
- Colors
- Typography
- Spacing
- Buttons
- Form elements
- Cards
- Tables
- Navigation
- Icons
- Modal dialogs

### 2.3 Information Hierarchy

Important information must be visually distinguishable.

Prioritize:
1. Page title.
2. Primary actions.
3. Important academic information.
4. Supporting information.
5. Secondary actions.

### 2.4 Role-Based Experience

The interface must adapt to the user's role.

Roles:
- Admin Akademik
- Dosen
- Mahasiswa

Each role should have relevant navigation, dashboard information, and authorized actions.

---

## 3. Color System

Inspired by UDINUS visual identity.

### Primary Colors

| Token | Color | Usage |
|---|---|---|
| Primary | #234B87 | Main navigation, primary buttons |
| Primary Dark | #193A6C | Hover and active states |
| Primary Light | #EAF1FA | Light backgrounds and selected states |
| Secondary | #F2C65C | Accent and highlights |
| Secondary Dark | #DDAE36 | Hover states for accent buttons |

### Neutral Colors

| Token | Color | Usage |
|---|---|---|
| Background | #F7F9FC | Application background |
| Surface | #FFFFFF | Cards and panels |
| Border | #E5E9F0 | Borders and dividers |
| Text Primary | #202B3C | Main text |
| Text Secondary | #64748B | Supporting text |
| Text Muted | #94A3B8 | Placeholder and disabled text |

### Semantic Colors

| State | Color | Usage |
|---|---|---|
| Success | #16A34A | Successful operations |
| Warning | #D97706 | Warnings and pending states |
| Danger | #DC2626 | Errors and failed states |
| Info | #2563EB | Information and notifications |

Use semantic colors consistently for academic statuses.

Examples:
- Aktif: Success
- Cuti: Warning
- Lulus: Success
- Dropout: Danger
- Belum Dinilai: Neutral
- Tidak Lulus: Danger

Do not use colors as the only indicator of status. Include readable labels.

---

## 4. Typography

Use a modern sans-serif typography system.

Preferred fonts:
- Plus Jakarta Sans
- Inter

Typography hierarchy:

| Element | Style |
|---|---|
| Page Title | 24–30px, Bold |
| Section Heading | 18–22px, Semibold |
| Card Title | 15–18px, Semibold |
| Body Text | 14–16px, Regular |
| Supporting Text | 12–14px, Regular |
| Table Content | 13–14px, Regular |
| Button | 14–15px, Medium |

Guidelines:
- Use consistent font weights.
- Avoid excessive font sizes.
- Maintain readable line height.
- Use tabular numbers for grades, SKS, and academic statistics where appropriate.

---

## 5. Layout and Navigation

Use a dashboard-oriented application layout.

### 5.1 Main Layout

Desktop layout:

- Sidebar navigation on the left.
- Top header on the right content area.
- Main content area.
- Optional breadcrumbs.
- Responsive content containers.

The sidebar should contain:
- Application identity.
- Navigation menu.
- Active menu indicator.
- User role information.
- Logout action.

The top header should contain:
- Page context.
- Notification access where applicable.
- User profile menu.
- Account information.

### 5.2 Sidebar

Use the primary blue color as the main brand reference.

Sidebar design:
- Clear navigation hierarchy.
- Simple line icons.
- Readable labels.
- Active menu highlighted using a lighter blue surface.
- Consistent spacing between navigation items.

Avoid excessive nested navigation.

### 5.3 Main Content

The main content should:
- Have sufficient whitespace.
- Use consistent horizontal padding.
- Align headings and content.
- Use cards for grouped information.
- Use tables for structured academic records.

### 5.4 Responsive Navigation

Desktop:
- Persistent sidebar.

Tablet:
- Collapsible sidebar.

Mobile:
- Drawer or compact navigation.
- Full-width content.
- Responsive tables or horizontally scrollable table containers.

---

## 6. Dashboard Design

Each user role has a different dashboard experience.

### 6.1 Admin Akademik Dashboard

Focus:
- Academic management.
- Student statistics.
- Block management.
- KRS monitoring.
- Grade management.

Suggested dashboard components:
- Total mahasiswa.
- Total dosen.
- Active academic year.
- Total active blocks.
- KRS statistics.
- Academic activity overview.
- Recent administrative activities.

### 6.2 Dosen Dashboard

Focus:
- Teaching responsibilities.
- Assigned blocks.
- Student assessment.
- Grade submission.

Suggested dashboard components:
- Assigned blocks.
- Number of students.
- Pending assessments.
- Completed assessments.
- Recent academic activities.
- Quick access to grade input.

### 6.3 Mahasiswa Dashboard

Focus:
- Personal academic information.
- Block registration.
- Academic progress.
- Assessment results.

Suggested dashboard components:
- Student identity.
- NIM and cohort.
- Current academic year.
- Registered blocks.
- Total SKS.
- Latest grades.
- Academic status.
- Academic progress.

---

## 7. Component Design Guidelines

### 7.1 Cards

Use cards to group related information.

Characteristics:
- White background.
- Subtle border.
- Rounded corners.
- Minimal shadow.
- Consistent internal padding.

Avoid excessive card nesting.

### 7.2 Buttons

Define consistent button variants:

Primary:
- Blue background.
- White text.
- Main actions.

Secondary:
- White or light neutral background.
- Blue text.
- Secondary actions.

Accent:
- Yellow background.
- Dark text.
- Important highlights.

Danger:
- Red background.
- White text.
- Destructive actions.

Button states:
- Default.
- Hover.
- Focus.
- Disabled.
- Loading.

### 7.3 Forms

Forms should:
- Use visible labels.
- Provide clear validation messages.
- Show required fields.
- Use appropriate input types.
- Prevent accidental duplicate submissions.
- Display server-side validation errors.

Use consistent form spacing and alignment.

### 7.4 Tables

Tables are important because the application manages academic records.

Requirements:
- Clear column headings.
- Consistent row spacing.
- Readable text.
- Subtle row dividers.
- Search and filtering where appropriate.
- Pagination for large datasets.
- Empty state.
- Loading state.
- Error state.

Important academic data such as NIM, grades, SKS, and status must remain easy to read.

### 7.5 Status Badges

Use semantic status indicators.

Examples:
- Aktif
- Cuti
- Lulus
- Dropout
- Belum Dinilai
- Lulus
- Tidak Lulus

Use subtle backgrounds and readable contrast.

### 7.6 Modal and Dialog

Use modal dialogs for:
- Confirmation.
- Create and edit forms when appropriate.
- Administrative grade overrides.
- Important warnings.

Destructive actions must require confirmation.

### 7.7 Notifications

Provide clear feedback for:
- Successful operations.
- Validation failures.
- Server errors.
- Unauthorized access.
- Important academic updates.

Use toast notifications for brief feedback and inline messages for form errors.

---

## 8. Page Design Guidelines

The following pages should share the same design language.

### Authentication
- Clean login interface.
- UDINUS-inspired blue and gold identity.
- Clear application title.
- Email and password fields.
- Password visibility toggle.
- Validation feedback.

### Student Management
- Student listing.
- Search and filters.
- Student detail.
- Create and edit forms.
- Academic status indicators.

### Lecturer Management
- Lecturer listing.
- Lecturer information.
- Assigned blocks.
- Create and edit forms.

### Block Management
- Block listing.
- Block details.
- SKS information.
- Semester information.
- Prerequisite configuration.
- Assessment component configuration.

### KRS Management
- Available blocks.
- Registered blocks.
- Prerequisite information.
- SKS calculation.
- Registration status.

Clearly communicate why a student cannot register for a block.

### Assessment Management
- Assigned blocks.
- Student list.
- Assessment components.
- Grade input.
- Remedial input.
- Final grade information.

Make assessment thresholds and OSCE requirements easy to identify.

### Academic Transcript
- Student academic profile.
- Block history.
- Assessment results.
- Letter grades.
- IPS and IPK.
- Academic progress.

### Audit Log
- User performing the action.
- Modified assessment.
- Previous value.
- New value.
- Modification reason.
- Timestamp.

Audit information should be presented in a clear, read-only format.

---

## 9. Icons and Visual Assets

Use Lucide icons consistently.

Guidelines:
- Prefer simple outline icons.
- Maintain consistent icon sizes.
- Use icons together with labels where clarity matters.
- Avoid mixing unrelated icon styles.

Do not use emojis as primary application icons.

Use official UDINUS branding assets only when authorized and available.

Do not recreate or distort the university logo.

---

## 10. Spacing, Borders, and Shadows

Use a consistent spacing scale.

Suggested spacing:
- 4px
- 8px
- 12px
- 16px
- 24px
- 32px
- 40px
- 48px

Border radius:
- Inputs: 8px
- Buttons: 8px
- Cards: 12px
- Dialogs: 12px

Shadows:
- Use subtle shadows only when necessary.
- Prefer borders and surface contrast over strong shadows.

---

## 11. Interaction and Accessibility

The application must support:

- Keyboard navigation.
- Visible focus indicators.
- Proper form labels.
- Accessible contrast.
- Clear validation messages.
- Responsive layouts.
- Appropriate button states.
- Confirmation for destructive actions.

Do not rely solely on color to communicate academic results or system status.

All interactive elements should have clear and predictable behavior.

---

## 12. Responsive Design

Support:
- Desktop: 1280px and above.
- Laptop: 1024px–1279px.
- Tablet: 768px–1023px.
- Mobile: Below 768px.

Requirements:
- No unintended horizontal overflow.
- Tables must remain usable.
- Navigation must adapt to smaller screens.
- Forms must fit mobile screens.
- Dashboard cards should adapt to available width.

---

## 13. Dark Mode

Dark mode is optional.

If implemented:
- Maintain the blue and gold brand identity.
- Use dark neutral surfaces.
- Ensure readable text contrast.
- Adapt borders and status indicators.
- Avoid simply inverting all colors.

Light mode should remain the primary interface unless otherwise required.

---

## 14. Design Implementation Rules for AI Agents

These rules must be followed during UI development.

1. Read this DESIGN.md before implementing or modifying UI.
2. Follow the defined color and typography system.
3. Maintain consistent component styles.
4. Reuse existing components where appropriate.
5. Do not introduce unnecessary UI libraries.
6. Do not redesign existing pages without a clear requirement.
7. Do not use random colors or inconsistent spacing.
8. Avoid excessive gradients, shadows, and animations.
9. Prioritize usability over decoration.
10. Maintain responsive behavior.
11. Ensure accessible interactions.
12. Keep UI components maintainable and reusable.

Before implementing a new page:
- Inspect existing components.
- Review the existing design system.
- Identify reusable elements.
- Prepare an implementation plan.

After implementation:
- Verify visual consistency.
- Test responsive layouts.
- Check loading, empty, and error states.
- Verify interactive behavior.

---

## 15. Final Design Direction

The final application should feel like a modern university academic management platform.

Visual direction:
- UDINUS-inspired blue and gold identity.
- Clean white surfaces.
- Modern typography.
- Structured dashboard layout.
- Professional academic tables.
- Consistent form components.
- Minimal and functional visual decoration.

The design should balance institutional identity with the usability requirements of an academic information system.

**Core principle:**

A professional academic application should be visually consistent, easy to understand, accessible, and efficient to operate.

Do not sacrifice usability for visual complexity.