# Forum Project

## Overview
This project is a **web forum** built with Go and SQLite.  
It allows users to:
- Register and log in with authentication.
- Create posts and comments.
- Like and dislike posts and comments.
- Filter posts by categories, created posts, or liked posts.
- View content as both registered and non-registered users.
- Run inside Docker for easy setup and deployment.

### Key Features
- **SQLite** database for storing users, posts, and comments.
- **Authentication** with sessions and cookies.
- **Likes/Dislikes** system for posts and comments.
- **Filtering** by categories and user actions.
- **Error handling** for both technical and HTTP errors.
- **Dockerized** application for containerization and portability.

---

## Team

| Name             | Username   |
|------------------|------------|
| Bandar Albi      | `#balbi`   |
| Ahmed Alsafseef  | `#aalsafse`|
| Mahmood Mohsen   | `#mamohsen`|
| Yousif Muhammad  | `#ymuhamma`|

---

## Tech Stack
- **Language**: Go
- **Database**: SQLite
- **Authentication**: Sessions & Cookies
- **Encryption**: bcrypt (for passwords)
- **Containerization**: Docker

---

## Setup
1. Clone this repository.
2. Build and run using Docker:
   ```bash
   docker build -t forum .
   docker run -p 8080:8080 forum
   ```
3. Visit [http://localhost:8080](http://localhost:8080) in your browser.

---

## Testing accounts
| Name | Email / Username | Password |
| :--- | :--- | :--- |
| ali ali | aliqli123q@gmail.com | Big1234! |
| ali ali | alipli123p@gmail.com | Big1234! |