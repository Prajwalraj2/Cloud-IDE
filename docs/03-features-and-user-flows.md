# DevOpsee - Features & User Flows
## Complete Feature Specification

---

## Table of Contents
1. [Product Vision](#product-vision)
2. [User Personas](#user-personas)
3. [Complete Feature List](#complete-feature-list)
4. [Detailed User Flows](#detailed-user-flows)
5. [API Specifications](#api-specifications)
6. [Database Schema](#database-schema)
7. [Real-time Communication](#real-time-communication)

---

## Product Vision

### Mission Statement
> Build a cloud-based development environment that allows developers to code from anywhere, on any device, with zero setup time.

### Core Value Propositions

| Value | Description |
|-------|-------------|
| **Zero Setup** | Start coding in seconds, no local environment needed |
| **Anywhere Access** | Code from any device with a browser |
| **Instant Share** | Share your development environment with a URL |
| **Consistent Environment** | Same environment for entire team |
| **Scalable Resources** | Get more CPU/RAM when you need it |

---

## User Personas

### Persona 1: Solo Developer (Primary)
```
┌─────────────────────────────────────────────────────────────────┐
│  👨‍💻 "Alex" - Freelance Full-Stack Developer                    │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Demographics:                                                  │
│  • Age: 25-35                                                   │
│  • Location: Remote (travels frequently)                        │
│  • Experience: 3-7 years                                        │
│                                                                 │
│  Goals:                                                         │
│  • Code from coffee shops, airports, client sites               │
│  • Quick prototype for client demos                             │
│  • Not worry about environment setup                            │
│                                                                 │
│  Pain Points:                                                   │
│  • "Works on my machine" issues                                 │
│  • Setting up dev environment takes hours                       │
│  • Can't work on certain devices (iPad, Chromebook)             │
│                                                                 │
│  Feature Priorities:                                            │
│  1. Fast workspace startup                                      │
│  2. Good terminal experience                                    │
│  3. VS Code-like editor                                         │
│  4. Git integration                                             │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Persona 2: Team Lead
```
┌─────────────────────────────────────────────────────────────────┐
│  👩‍💼 "Sarah" - Engineering Manager                               │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Demographics:                                                  │
│  • Age: 30-45                                                   │
│  • Location: Tech hub city                                      │
│  • Experience: 8+ years                                         │
│                                                                 │
│  Goals:                                                         │
│  • Onboard new developers instantly                             │
│  • Standardize development environment                          │
│  • Review PRs without cloning locally                           │
│                                                                 │
│  Pain Points:                                                   │
│  • New hire setup takes 1-2 days                                │
│  • "It works on my machine" across team                         │
│  • Security concerns with local data                            │
│                                                                 │
│  Feature Priorities:                                            │
│  1. Team workspace templates                                    │
│  2. Collaboration features                                      │
│  3. Usage analytics                                             │
│  4. SSO/Enterprise auth                                         │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Persona 3: Student/Learner
```
┌─────────────────────────────────────────────────────────────────┐
│  🎓 "Jordan" - Computer Science Student                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Demographics:                                                  │
│  • Age: 18-25                                                   │
│  • Location: College campus                                     │
│  • Experience: 0-2 years                                        │
│                                                                 │
│  Goals:                                                         │
│  • Complete coding assignments                                  │
│  • Learn new languages/frameworks                               │
│  • Work on school computers (no install rights)                 │
│                                                                 │
│  Pain Points:                                                   │
│  • Can't install dev tools on lab computers                     │
│  • Chromebook/old laptop can't run heavy IDEs                   │
│  • Loses work when switching between devices                    │
│                                                                 │
│  Feature Priorities:                                            │
│  1. Free tier availability                                      │
│  2. Multiple language support                                   │
│  3. Easy to use (no complex setup)                              │
│  4. Save work automatically                                     │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

---

## Complete Feature List

### 🔐 Authentication & User Management

| Feature | Description | Status |
|---------|-------------|--------|
| **Email/Password Auth** | Traditional signup with email verification | MVP |
| **GitHub OAuth** | One-click login with GitHub | MVP |
| **Google OAuth** | One-click login with Google | MVP |
| **GitLab OAuth** | Login with GitLab | Post-MVP |
| **SSO/SAML** | Enterprise single sign-on | Enterprise |
| **MFA** | Two-factor authentication | Post-MVP |
| **Profile Management** | Update avatar, name, email | MVP |
| **API Keys** | Generate API keys for CLI access | Post-MVP |
| **Session Management** | View/revoke active sessions | MVP |

### 📁 Workspace Management

| Feature | Description | Status |
|---------|-------------|--------|
| **Create from Template** | Node.js, Python, Go, Rust templates | MVP |
| **Import from GitHub** | Clone any public/private repo | MVP |
| **Import from GitLab** | Clone from GitLab | Post-MVP |
| **Import from Bitbucket** | Clone from Bitbucket | Post-MVP |
| **Upload Files** | Drag-and-drop file upload | MVP |
| **Workspace Settings** | Name, description, visibility | MVP |
| **Environment Variables** | Encrypted env vars | MVP |
| **Custom Docker Image** | Use your own Dockerfile | Post-MVP |
| **Workspace Templates** | Save workspace as template | Post-MVP |
| **Workspace Duplication** | Clone existing workspace | MVP |
| **Workspace Archiving** | Archive old workspaces | MVP |
| **Bulk Actions** | Delete/archive multiple | Post-MVP |

### ✏️ Code Editor

| Feature | Description | Status |
|---------|-------------|--------|
| **Monaco Editor** | VS Code's editor engine | MVP |
| **Syntax Highlighting** | All major languages | MVP |
| **IntelliSense** | Autocomplete, suggestions | MVP |
| **Go to Definition** | Navigate to symbol definition | MVP |
| **Find References** | Find all symbol references | MVP |
| **Multi-cursor** | Edit multiple lines | MVP |
| **Find & Replace** | Search with regex | MVP |
| **Code Folding** | Collapse code blocks | MVP |
| **Minimap** | Code overview sidebar | MVP |
| **Themes** | Light/dark/custom themes | MVP |
| **Keybindings** | VS Code/Vim/Emacs modes | MVP |
| **Bracket Matching** | Highlight matching brackets | MVP |
| **Auto-format** | Prettier/ESLint integration | Post-MVP |
| **Snippets** | Code snippets | Post-MVP |
| **Git Diff View** | Inline diff visualization | MVP |

### 📂 File Explorer

| Feature | Description | Status |
|---------|-------------|--------|
| **Tree View** | Hierarchical file browser | MVP |
| **Create File/Folder** | Right-click or button | MVP |
| **Rename** | Inline rename | MVP |
| **Delete** | Move to trash | MVP |
| **Move/Copy** | Drag-and-drop or cut/paste | MVP |
| **Upload Files** | Drag files into explorer | MVP |
| **Download Files** | Download file/folder as zip | MVP |
| **Search Files** | Fuzzy file search (Cmd+P) | MVP |
| **Search in Files** | Full-text search (Cmd+Shift+F) | MVP |
| **File Icons** | Language-specific icons | MVP |
| **Hidden Files** | Show/hide dotfiles | MVP |
| **File Watchers** | Auto-reload on change | MVP |

### 💻 Terminal

| Feature | Description | Status |
|---------|-------------|--------|
| **Full PTY Terminal** | Real shell experience | MVP |
| **Multiple Terminals** | Open multiple sessions | MVP |
| **Split Terminal** | Horizontal/vertical split | MVP |
| **Terminal Tabs** | Tab-based terminal management | MVP |
| **Copy/Paste** | Clipboard support | MVP |
| **Scrollback** | 10,000 line history | MVP |
| **Search in Terminal** | Find text in output | MVP |
| **Clear Terminal** | Clear command | MVP |
| **Shell Selection** | bash/zsh/fish | Post-MVP |
| **Terminal Profiles** | Custom shell profiles | Post-MVP |

### 🌐 Preview & Port Forwarding

| Feature | Description | Status |
|---------|-------------|--------|
| **Auto Port Detection** | Detect when app starts | MVP |
| **Preview Pane** | In-IDE preview window | MVP |
| **Open in New Tab** | Full browser preview | MVP |
| **Public URLs** | Share preview link | MVP |
| **Custom Ports** | Forward any port (3000-3010) | MVP |
| **HTTPS Preview** | Secure preview URLs | MVP |
| **Hot Reload** | Auto-refresh on save | MVP |

### 🔀 Git Integration

| Feature | Description | Status |
|---------|-------------|--------|
| **Clone Repository** | Clone via HTTPS/SSH | MVP |
| **Commit Changes** | Stage, commit, push | MVP |
| **Branch Management** | Create, switch, delete branches | MVP |
| **Pull/Push** | Sync with remote | MVP |
| **Merge** | Merge branches | MVP |
| **Conflict Resolution** | Visual merge editor | Post-MVP |
| **Git History** | View commit history | MVP |
| **Git Blame** | Line-by-line attribution | Post-MVP |
| **GitHub Integration** | Create PRs, view issues | Post-MVP |
| **SSH Key Management** | Add/manage SSH keys | MVP |

### 👥 Collaboration

| Feature | Description | Status |
|---------|-------------|--------|
| **Share Workspace** | Invite via email/link | Post-MVP |
| **Real-time Editing** | See others' cursors | Post-MVP |
| **Chat** | In-workspace messaging | Post-MVP |
| **Audio/Video** | Built-in calls | Future |
| **Comments** | Code comments | Future |
| **Permissions** | Read/write/admin roles | Post-MVP |

### 📊 Dashboard

| Feature | Description | Status |
|---------|-------------|--------|
| **Workspace List** | View all workspaces | MVP |
| **Quick Actions** | Start/stop/delete | MVP |
| **Resource Usage** | CPU/memory/storage used | MVP |
| **Activity Feed** | Recent actions | Post-MVP |
| **Favorites** | Pin frequent workspaces | MVP |
| **Search/Filter** | Find workspaces | MVP |
| **Sort Options** | By name/date/status | MVP |

### 💰 Billing & Plans

| Feature | Description | Status |
|---------|-------------|--------|
| **Free Tier** | 2 workspaces, limited resources | MVP |
| **Pro Plan** | $20/mo, 10 workspaces | MVP |
| **Team Plan** | $50/user/mo, team features | Post-MVP |
| **Usage Dashboard** | Track usage | MVP |
| **Billing History** | View invoices | MVP |
| **Payment Methods** | Credit card, PayPal | MVP |
| **Upgrade/Downgrade** | Self-service plan changes | MVP |

### ⚙️ Settings

| Feature | Description | Status |
|---------|-------------|--------|
| **Profile Settings** | Name, avatar, bio | MVP |
| **Editor Settings** | Theme, font, keybindings | MVP |
| **Notification Prefs** | Email notifications | MVP |
| **Connected Accounts** | GitHub, GitLab, etc. | MVP |
| **Security Settings** | Password, MFA, sessions | MVP |
| **Data Export** | Export all data (GDPR) | MVP |
| **Delete Account** | Self-service deletion | MVP |

---

## Detailed User Flows

### Flow 1: New User Signup

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              NEW USER SIGNUP FLOW                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  1. USER LANDS ON HOMEPAGE                                                          │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  devopsee.io                                                            │     │
│     │  ┌───────────────────────────────────────────────────────────────────┐  │     │
│     │  │  🚀 Code from Anywhere                                            │  │     │
│     │  │  The cloud IDE for modern developers                              │  │     │
│     │  │                                                                   │  │     │
│     │  │  [Get Started Free]  [View Demo]                                  │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ Click "Get Started Free"                   │
│                                        ▼                                            │
│  2. SIGNUP PAGE                                                                     │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  Create your account                                                    │     │
│     │                                                                         │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  [🐙 Continue with GitHub]                                      │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  [G Continue with Google]                                       │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  ────────────────── or ──────────────────                               │     │
│     │                                                                         │     │
│     │  Email:    [________________________]                                   │     │
│     │  Password: [________________________]                                   │     │
│     │                                                                         │     │
│     │  [Create Account]                                                       │     │
│     │                                                                         │     │
│     │  Already have an account? [Log in]                                      │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User clicks "Continue with GitHub"         │
│                                        ▼                                            │
│  3. GITHUB OAUTH                                                                    │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  github.com                                                             │     │
│     │  ┌───────────────────────────────────────────────────────────────────┐  │     │
│     │  │  Authorize DevOpsee                                               │  │     │
│     │  │                                                                   │  │     │
│     │  │  DevOpsee wants to access your account                            │  │     │
│     │  │                                                                   │  │     │
│     │  │  ✓ Read your profile data                                         │  │     │
│     │  │  ✓ Read your email                                                │  │     │
│     │  │  ✓ Access your repositories (public and private)                  │  │     │
│     │  │                                                                   │  │     │
│     │  │  [Authorize devopsee]  [Cancel]                                   │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User authorizes                            │
│                                        ▼                                            │
│  4. ONBOARDING (First-time users)                                                   │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  Welcome, Alex! 👋                                                      │     │
│     │                                                                         │     │
│     │  Let's get you started:                                                 │     │
│     │                                                                         │     │
│     │  What do you primarily code in?                                         │     │
│     │  ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐ ┌─────┐                                │     │
│     │  │ JS  │ │ TS  │ │ Py  │ │ Go  │ │Other│                                │     │
│     │  └─────┘ └─────┘ └─────┘ └─────┘ └─────┘                                │     │
│     │                                                                         │     │
│     │  How will you use DevOpsee?                                             │     │
│     │  ○ Personal projects                                                    │     │
│     │  ○ Work/Professional                                                    │     │
│     │  ○ Learning/Education                                                   │     │
│     │                                                                         │     │
│     │  [Continue]                                                             │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User completes onboarding                  │
│                                        ▼                                            │
│  5. DASHBOARD (Empty state)                                                         │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  DevOpsee    Workspaces    Settings    [Alex ▾]                 │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  ┌───────────────────────────────────────────────────────────────────┐  │     │
│     │  │                                                                   │  │     │
│     │  │               🎉 Welcome to DevOpsee!                             │  │     │
│     │  │                                                                   │  │     │
│     │  │        Create your first workspace to get started                 │  │     │
│     │  │                                                                   │  │     │
│     │  │  ┌──────────────────────┐  ┌──────────────────────┐               │  │     │
│     │  │  │  📦 Start from       │  │  🔗 Import from      │               │  │     │
│     │  │  │     Template         │  │     GitHub           │               │  │     │
│     │  │  │                      │  │                      │               │  │     │
│     │  │  │  React, Node,        │  │  Clone any repo      │               │  │     │
│     │  │  │  Python, Go...       │  │  and start coding    │               │  │     │
│     │  │  └──────────────────────┘  └──────────────────────┘               │  │     │
│     │  │                                                                   │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     │                                                                         │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Flow 2: Create Workspace from GitHub

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                        CREATE WORKSPACE FROM GITHUB                                  │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  1. USER CLICKS "Import from GitHub"                                                │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  Import Repository                                              [×]    │     │
│     │                                                                         │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  🔍 Search your repositories...                                 │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  Recent repositories:                                                   │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  ☐ alex/my-react-app           React, TypeScript    ⭐ 12       │    │     │
│     │  │  ☐ alex/node-api               Node.js              ⭐ 5        │    │     │
│     │  │  ☐ alex/portfolio              Next.js              ⭐ 3        │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  Or paste a Git URL:                                                    │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  https://github.com/...                                         │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  [Cancel]                                              [Import →]       │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User selects "my-react-app"                │
│                                        ▼                                            │
│  2. CONFIGURE WORKSPACE                                                             │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  Configure Workspace                                            [×]    │     │
│     │                                                                         │     │
│     │  Repository: alex/my-react-app                                          │     │
│     │                                                                         │     │
│     │  Workspace Name:                                                        │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  my-react-app                                                   │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  Branch:                                                                │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  main                                                       ▾   │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  Environment:                                                           │     │
│     │  ┌─────────────────────────────────────────────────────────────────┐    │     │
│     │  │  Node.js 20 (detected from package.json)                    ▾   │    │     │
│     │  └─────────────────────────────────────────────────────────────────┘    │     │
│     │                                                                         │     │
│     │  Resources (Free plan):                                                 │     │
│     │  • 1 CPU core                                                           │     │
│     │  • 1 GB RAM                                                             │     │
│     │  • 5 GB Storage                                                         │     │
│     │                                                                         │     │
│     │  [Upgrade for more resources]                                           │     │
│     │                                                                         │     │
│     │  [Cancel]                                         [Create Workspace]    │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User clicks "Create Workspace"             │
│                                        ▼                                            │
│  3. WORKSPACE STARTING                                                              │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │                                                                         │     │
│     │                                                                         │     │
│     │                    🚀 Starting your workspace...                        │     │
│     │                                                                         │     │
│     │                    ████████████░░░░░░░░░░░░░░░░░░ 40%                    │     │
│     │                                                                         │     │
│     │                    ✓ Creating container                                 │     │
│     │                    ✓ Cloning repository                                 │     │
│     │                    ◌ Installing dependencies                            │     │
│     │                    ○ Starting VS Code                                   │     │
│     │                                                                         │     │
│     │                    Estimated time: ~30 seconds                          │     │
│     │                                                                         │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ After ~20-30 seconds                       │
│                                        ▼                                            │
│  4. WORKSPACE READY                                                                 │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │                                                                         │     │
│     │                    ✅ Workspace is ready!                               │     │
│     │                                                                         │     │
│     │                    Redirecting to IDE...                                │     │
│     │                                                                         │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ Auto-redirect                              │
│                                        ▼                                            │
│  5. IDE OPENS                                                                       │
│     URL: https://ws-a1b2c3.devopsee.io                                              │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  ┌───────────────────────────────────────────────────────────────────┐  │     │
│     │  │  📁 EXPLORER    │  index.tsx                              │ × │ □ │  │     │
│     │  ├──────────────────┼────────────────────────────────────────────────┤  │     │
│     │  │  ▼ MY-REACT-APP │  1  import React from 'react';                  │  │     │
│     │  │    ▼ src        │  2  import ReactDOM from 'react-dom/client';    │  │     │
│     │  │      index.tsx  │  3                                              │  │     │
│     │  │      App.tsx    │  4  const root = ReactDOM.createRoot(           │  │     │
│     │  │      ▼ components  5    document.getElementById('root')           │  │     │
│     │  │    package.json │  6  );                                          │  │     │
│     │  │    tsconfig.json│  7                                              │  │     │
│     │  │    README.md    │  8  root.render(<App />);                       │  │     │
│     │  │                 │                                                 │  │     │
│     │  ├──────────────────┴────────────────────────────────────────────────┤  │     │
│     │  │  TERMINAL                                                    + □  │  │     │
│     │  │  coder@workspace:~/project$ npm install                           │  │     │
│     │  │  added 1247 packages in 12s                                       │  │     │
│     │  │  coder@workspace:~/project$ █                                     │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Flow 3: Running and Previewing an App

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           RUN AND PREVIEW APPLICATION                                │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  1. USER RUNS DEV SERVER IN TERMINAL                                                │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  TERMINAL                                                               │     │
│     │  coder@workspace:~/project$ npm run dev                                 │     │
│     │                                                                         │     │
│     │  > my-react-app@1.0.0 dev                                               │     │
│     │  > vite                                                                 │     │
│     │                                                                         │     │
│     │  VITE v5.0.0  ready in 342 ms                                           │     │
│     │                                                                         │     │
│     │  ➜  Local:   http://localhost:5173/                                     │     │
│     │  ➜  Network: http://10.0.0.1:5173/                                      │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ Port detected automatically                │
│                                        ▼                                            │
│  2. PORT FORWARDING NOTIFICATION                                                    │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  ┌───────────────────────────────────────────────────────────────────┐  │     │
│     │  │  🌐 Port 5173 detected                                     [×]   │  │     │
│     │  │                                                                   │  │     │
│     │  │  Your app is running! Would you like to open a preview?           │  │     │
│     │  │                                                                   │  │     │
│     │  │  [Open Preview]  [Open in New Tab]  [Copy URL]  [Dismiss]         │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User clicks "Open Preview"                 │
│                                        ▼                                            │
│  3. SPLIT VIEW WITH PREVIEW                                                         │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  ┌──────────────────────────────┬────────────────────────────────────┐  │     │
│     │  │        CODE EDITOR           │         PREVIEW PANE               │  │     │
│     │  │                              │                                    │  │     │
│     │  │  function App() {            │  ┌────────────────────────────────┐│  │     │
│     │  │    return (                  │  │ 🔗 5173-ws-a1b2c3.devopsee.io  ││  │     │
│     │  │      <div>                   │  ├────────────────────────────────┤│  │     │
│     │  │        <h1>Hello World</h1>  │  │                                ││  │     │
│     │  │      </div>                  │  │        Hello World             ││  │     │
│     │  │    );                        │  │                                ││  │     │
│     │  │  }                           │  │                                ││  │     │
│     │  │                              │  │                                ││  │     │
│     │  │                              │  └────────────────────────────────┘│  │     │
│     │  │                              │                                    │  │     │
│     │  ├──────────────────────────────┴────────────────────────────────────┤  │     │
│     │  │  TERMINAL                                                         │  │     │
│     │  │  [HMR] connected                                                  │  │     │
│     │  └───────────────────────────────────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                        │                                            │
│                                        │ User edits code                            │
│                                        ▼                                            │
│  4. HOT RELOAD IN ACTION                                                            │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │  User changes: "Hello World" → "Hello DevOpsee! 🚀"                     │     │
│     │                                                                         │     │
│     │  ┌──────────────────────────────┬────────────────────────────────────┐  │     │
│     │  │        CODE EDITOR           │         PREVIEW PANE               │  │     │
│     │  │                              │                                    │  │     │
│     │  │  function App() {            │  ┌────────────────────────────────┐│  │     │
│     │  │    return (                  │  │ 🔗 5173-ws-a1b2c3.devopsee.io  ││  │     │
│     │  │      <div>                   │  ├────────────────────────────────┤│  │     │
│     │  │        <h1>Hello DevOpsee!🚀│  │                                ││  │     │
│     │  │      </div>          ▲       │  │     Hello DevOpsee! 🚀         ││  │     │
│     │  │    );                │       │  │              ▲                 ││  │     │
│     │  │  }                   │       │  │              │                 ││  │     │
│     │  │               User types     │  │     Auto-updated (HMR)         ││  │     │
│     │  │                              │  └────────────────────────────────┘│  │     │
│     │  │                              │                                    │  │     │
│     │  └──────────────────────────────┴────────────────────────────────────┘  │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                                                                     │
│  5. SHARE PREVIEW URL                                                               │
│     ┌─────────────────────────────────────────────────────────────────────────┐     │
│     │                                                                         │     │
│     │  Public Preview URL:                                                    │     │
│     │  https://5173-ws-a1b2c3.devopsee.io                                     │     │
│     │                                                                         │     │
│     │  ✓ Anyone with this link can view your running app                      │     │
│     │  ✓ URL is unique to your workspace                                      │     │
│     │  ✓ HTTPS secured                                                        │     │
│     │                                                                         │     │
│     └─────────────────────────────────────────────────────────────────────────┘     │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## API Specifications

### REST API Endpoints

```
BASE URL: https://api.devopsee.io/v1

┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              AUTHENTICATION                                          │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  POST   /auth/signup              Create new account                                │
│  POST   /auth/login               Login with email/password                         │
│  POST   /auth/logout              Logout (invalidate token)                         │
│  POST   /auth/refresh             Refresh access token                              │
│  GET    /auth/me                  Get current user                                  │
│  POST   /auth/oauth/github        OAuth with GitHub                                 │
│  POST   /auth/oauth/google        OAuth with Google                                 │
│  POST   /auth/forgot-password     Request password reset                            │
│  POST   /auth/reset-password      Reset password with token                         │
│                                                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              WORKSPACES                                              │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  GET    /workspaces               List user's workspaces                            │
│  POST   /workspaces               Create new workspace                              │
│  GET    /workspaces/:id           Get workspace details                             │
│  PATCH  /workspaces/:id           Update workspace                                  │
│  DELETE /workspaces/:id           Delete workspace                                  │
│  POST   /workspaces/:id/start     Start workspace                                   │
│  POST   /workspaces/:id/stop      Stop workspace                                    │
│  POST   /workspaces/:id/restart   Restart workspace                                 │
│  GET    /workspaces/:id/status    Get workspace status                              │
│  GET    /workspaces/:id/logs      Get workspace logs                                │
│                                                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              FILES                                                   │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  GET    /workspaces/:id/files     List files in directory                           │
│  GET    /workspaces/:id/files/*   Get file content                                  │
│  PUT    /workspaces/:id/files/*   Create/update file                                │
│  DELETE /workspaces/:id/files/*   Delete file                                       │
│  POST   /workspaces/:id/files/move     Move/rename file                             │
│  POST   /workspaces/:id/files/upload   Upload files                                 │
│  GET    /workspaces/:id/files/download Download file/folder                         │
│                                                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              GIT                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  GET    /workspaces/:id/git/status      Git status                                  │
│  GET    /workspaces/:id/git/branches    List branches                               │
│  POST   /workspaces/:id/git/checkout    Checkout branch                             │
│  POST   /workspaces/:id/git/commit      Commit changes                              │
│  POST   /workspaces/:id/git/push        Push to remote                              │
│  POST   /workspaces/:id/git/pull        Pull from remote                            │
│  GET    /workspaces/:id/git/log         Commit history                              │
│                                                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              TEMPLATES                                               │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  GET    /templates                List available templates                          │
│  GET    /templates/:id            Get template details                              │
│                                                                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                              USER                                                    │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  GET    /user/profile             Get user profile                                  │
│  PATCH  /user/profile             Update profile                                    │
│  GET    /user/settings            Get user settings                                 │
│  PATCH  /user/settings            Update settings                                   │
│  GET    /user/usage               Get usage statistics                              │
│  GET    /user/billing             Get billing info                                  │
│  POST   /user/billing/subscribe   Subscribe to plan                                 │
│  DELETE /user/billing/cancel      Cancel subscription                               │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### WebSocket Endpoints

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                              WEBSOCKET ENDPOINTS                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  wss://api.devopsee.io/ws/terminal/:workspaceId                                     │
│  ├── Connect: Establish terminal session                                           │
│  ├── Message types:                                                                 │
│  │   ├── { type: "input", data: "ls -la\n" }     → Send keystrokes                  │
│  │   ├── { type: "output", data: "..." }         ← Receive output                   │
│  │   ├── { type: "resize", cols: 120, rows: 40 } → Resize terminal                  │
│  │   └── { type: "ping" } / { type: "pong" }     ↔ Keep alive                       │
│  └── Close: End session                                                             │
│                                                                                     │
│  wss://api.devopsee.io/ws/files/:workspaceId                                        │
│  ├── Connect: Subscribe to file changes                                            │
│  ├── Message types:                                                                 │
│  │   ├── { type: "change", path: "/src/App.tsx", content: "..." }                   │
│  │   ├── { type: "create", path: "/src/new.tsx" }                                   │
│  │   ├── { type: "delete", path: "/src/old.tsx" }                                   │
│  │   └── { type: "rename", from: "...", to: "..." }                                 │
│  └── Close: Unsubscribe                                                             │
│                                                                                     │
│  wss://api.devopsee.io/ws/status/:workspaceId                                       │
│  ├── Connect: Subscribe to workspace status                                        │
│  ├── Message types:                                                                 │
│  │   ├── { type: "status", status: "running" | "stopped" | "error" }                │
│  │   ├── { type: "metrics", cpu: 45, memory: 512, disk: 1024 }                      │
│  │   └── { type: "port", port: 3000, url: "https://..." }                           │
│  └── Close: Unsubscribe                                                             │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Database Schema

### PostgreSQL Tables

```sql
-- Users table
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email           VARCHAR(255) UNIQUE NOT NULL,
    password_hash   VARCHAR(255),
    name            VARCHAR(255),
    avatar_url      VARCHAR(500),
    
    -- OAuth
    github_id       VARCHAR(100),
    google_id       VARCHAR(100),
    
    -- Settings
    settings        JSONB DEFAULT '{}',
    
    -- Plan
    plan            VARCHAR(50) DEFAULT 'free',
    plan_expires_at TIMESTAMP,
    
    -- Metadata
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    last_login_at   TIMESTAMP,
    email_verified  BOOLEAN DEFAULT FALSE
);

-- Workspaces table
CREATE TABLE workspaces (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    
    -- Source
    source_type     VARCHAR(50), -- 'template', 'github', 'upload'
    source_url      VARCHAR(500),
    source_branch   VARCHAR(100),
    
    -- Environment
    template        VARCHAR(100), -- 'nodejs', 'python', 'go'
    docker_image    VARCHAR(255),
    env_vars        JSONB DEFAULT '{}',
    
    -- Resources
    cpu_limit       VARCHAR(20) DEFAULT '1000m',
    memory_limit    VARCHAR(20) DEFAULT '1Gi',
    storage_limit   VARCHAR(20) DEFAULT '5Gi',
    
    -- Status
    status          VARCHAR(50) DEFAULT 'stopped', -- creating, running, stopped, error
    pod_name        VARCHAR(255),
    pod_ip          VARCHAR(50),
    ingress_url     VARCHAR(255),
    
    -- Metadata
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW(),
    last_accessed   TIMESTAMP,
    
    UNIQUE(user_id, name)
);

-- Sessions table
CREATE TABLE sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    token_hash      VARCHAR(255) UNIQUE NOT NULL,
    ip_address      INET,
    user_agent      TEXT,
    created_at      TIMESTAMP DEFAULT NOW(),
    expires_at      TIMESTAMP NOT NULL
);

-- Usage tracking
CREATE TABLE usage_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID REFERENCES users(id) ON DELETE CASCADE,
    workspace_id    UUID REFERENCES workspaces(id) ON DELETE SET NULL,
    event_type      VARCHAR(50), -- 'workspace_start', 'workspace_stop', 'file_save'
    metadata        JSONB DEFAULT '{}',
    created_at      TIMESTAMP DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_workspaces_user_id ON workspaces(user_id);
CREATE INDEX idx_workspaces_status ON workspaces(status);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_usage_logs_user_id ON usage_logs(user_id);
CREATE INDEX idx_usage_logs_created_at ON usage_logs(created_at);
```

---

## Real-time Communication

### WebSocket Architecture

```
┌─────────────────────────────────────────────────────────────────────────────────────┐
│                           WEBSOCKET ARCHITECTURE                                     │
├─────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                     │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │                              BROWSER                                         │    │
│  │                                                                             │    │
│  │  ┌───────────────────┐  ┌───────────────────┐  ┌───────────────────────┐    │    │
│  │  │  Terminal Client  │  │   Editor Client   │  │  Status Client        │    │    │
│  │  │  (xterm.js)       │  │  (Monaco)         │  │  (React Query)        │    │    │
│  │  └─────────┬─────────┘  └─────────┬─────────┘  └───────────┬───────────┘    │    │
│  │            │                      │                        │                │    │
│  │            │ WebSocket            │ WebSocket              │ WebSocket      │    │
│  │            │                      │                        │                │    │
│  └────────────┼──────────────────────┼────────────────────────┼────────────────┘    │
│               │                      │                        │                     │
│               └──────────────────────┼────────────────────────┘                     │
│                                      │                                              │
│                                      ▼                                              │
│  ┌─────────────────────────────────────────────────────────────────────────────┐    │
│  │                           API GATEWAY (Go)                                   │    │
│  │                                                                             │    │
│  │  ┌─────────────────────────────────────────────────────────────────────┐    │    │
│  │  │                    WebSocket Hub (gorilla/websocket)                 │    │    │
│  │  │                                                                      │    │    │
│  │  │  ┌─────────────────┐                                                 │    │    │
│  │  │  │  Connection Pool│  Map[workspaceId] → []*Connection               │    │    │
│  │  │  └─────────────────┘                                                 │    │    │
│  │  │                                                                      │    │    │
│  │  │  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────────┐   │    │    │
│  │  │  │TerminalHandler  │  │  FileHandler    │  │  StatusHandler      │   │    │    │
│  │  │  │                 │  │                 │  │                     │   │    │    │
│  │  │  │ • Auth check    │  │ • Auth check    │  │ • Auth check        │   │    │    │
│  │  │  │ • Get pod IP    │  │ • File watch    │  │ • Subscribe metrics │   │    │    │
│  │  │  │ • Proxy to pod  │  │ • Broadcast     │  │ • Port detection    │   │    │    │
│  │  │  └────────┬────────┘  └────────┬────────┘  └──────────┬──────────┘   │    │    │
│  │  │           │                    │                      │              │    │    │
│  │  └───────────┼────────────────────┼──────────────────────┼──────────────┘    │    │
│  │              │                    │                      │                   │    │
│  └──────────────┼────────────────────┼──────────────────────┼───────────────────┘    │
│                 │                    │                      │                        │
│                 ▼                    ▼                      ▼                        │
│  ┌──────────────────────┐  ┌──────────────────┐  ┌─────────────────────────────┐    │
│  │   WORKSPACE POD      │  │    REDIS         │  │     PROMETHEUS              │    │
│  │                      │  │                  │  │                             │    │
│  │  ┌────────────────┐  │  │  Pub/Sub for     │  │  Metrics for                │    │
│  │  │  PTY Process   │  │  │  file changes    │  │  CPU, Memory, etc.          │    │
│  │  │  /bin/bash     │  │  │                  │  │                             │    │
│  │  └────────────────┘  │  │                  │  │                             │    │
│  │                      │  │                  │  │                             │    │
│  └──────────────────────┘  └──────────────────┘  └─────────────────────────────┘    │
│                                                                                     │
└─────────────────────────────────────────────────────────────────────────────────────┘
```

### Message Protocol

```typescript
// Terminal Messages
interface TerminalMessage {
  type: 'input' | 'output' | 'resize' | 'ping' | 'pong' | 'error';
  data?: string;          // For input/output
  cols?: number;          // For resize
  rows?: number;          // For resize
  error?: string;         // For error
}

// File Sync Messages
interface FileMessage {
  type: 'change' | 'create' | 'delete' | 'rename' | 'sync';
  path: string;
  content?: string;       // For change
  newPath?: string;       // For rename
  files?: FileNode[];     // For sync (initial)
}

// Status Messages
interface StatusMessage {
  type: 'status' | 'metrics' | 'port' | 'log';
  status?: 'creating' | 'running' | 'stopped' | 'error';
  metrics?: {
    cpu: number;          // Percentage
    memory: number;       // MB
    disk: number;         // MB
  };
  port?: {
    number: number;
    url: string;
    isPublic: boolean;
  };
  log?: {
    level: 'info' | 'warn' | 'error';
    message: string;
    timestamp: string;
  };
}
```

---

## Next Steps

See the following documents for implementation details:
- `04-implementation-guide.md` - Step-by-step implementation
- `05-kubernetes-manifests.md` - K8s configurations
- `06-cicd-pipeline.md` - CI/CD setup

