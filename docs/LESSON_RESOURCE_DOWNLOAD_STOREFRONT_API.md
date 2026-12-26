# Lesson Material Download — Storefront Guide

**API base:** `https://<api-host>/v1`  
**Auth:** `app-key` + student `Authorization: Bearer <jwt>`

লেসন ভিডিও অফলাইন ডাউনলোড আলাদা। এই ডক শুধু **লেসন ম্যাটেরিয়াল** (PDF / Word / ZIP) এর জন্য।

Curriculum-এ ম্যাটেরিয়াল আসে `course_chapters[].course_lessons[].resources[]` থেকে (`GET /course/{slug}` বা `GET /enrolled/courses`)।

R2/CDN URL ব্রাউজার থেকে `fetch()` করলে CORS-এ আটকায়। তাই অ্যাপ/ওয়েব **এই API** দিয়ে ফাইল নামাবে।

---

## 1. Download endpoint

```
GET /v1/course/{slug}/lessons/{lessonId}/resources/{resourceId}/download
```

**Headers**

```
app-key: <tenant_app_key>
Authorization: Bearer <student_jwt>
```

এনরোল্ড স্টুডেন্ট, অথবা `is_public` ফ্রি লেসন।

### Browser / WebView — file stream (default)

সরাসরি ফাইল বাইট আসে:

- `Content-Type`: যেমন `application/pdf`
- `Content-Disposition`: `attachment; filename="..."` (ডিফল্ট ডাউনলোড)

চোখের বাটনে প্রিভিউ চাইলে:

```
GET /v1/course/{slug}/lessons/{lessonId}/resources/{resourceId}/download?disposition=inline
```

তখন `Content-Disposition: inline` আসে — ব্রাউজার ফাইল খুলবে, সেভ করবে না।

ওয়েবে authenticated `fetch` → blob → `<a download>` ব্যবহার করুন। `window.open(resource.file_path)` মোবাইল ব্রাউজারে PDF ডাউনলোড করে ফেলতে পারে। ডাউনলোড বাটনে কখনো `window.open` ব্যবহার করবেন না।

### Mobile — `?format=json`

```
GET /v1/course/{slug}/lessons/{lessonId}/resources/{resourceId}/download?format=json
```

```json
{
  "data": {
    "download_url": "https://cdn.example.com/1797073820_notes.pdf",
    "file_name": "notes.pdf",
    "content_type": "application/pdf"
  }
}
```

নেটিভ অ্যাপ `download_url` থেকে ফাইল সেভ করতে পারে (CORS লাগে না)। চাইলে একই download path-এ Bearer হেডার দিয়েও স্ট্রিম নামাতে পারে।

---

## 2. Errors

| HTTP | code | UI |
|------|------|-----|
| `401` | `UNAUTHORIZED` | Login |
| `403` | `NOT_ENROLLED` | Enroll CTA |
| `404` | `LESSON_NOT_FOUND` / `RESOURCE_NOT_FOUND` | Material missing |

---

## 3. Resource object

```json
{
  "id": 7,
  "course_id": 5,
  "lesson_id": 42,
  "mime_type": "application/pdf",
  "title": "chapter-notes.pdf",
  "file_path": "https://cdn.example.com/chapter-notes.pdf",
  "url": "https://cdn.example.com/chapter-notes.pdf",
  "file_size": 20480
}
```

পুরনো রো-তে `mime_type` যদি `application/octet-stream` থাকে, API ফাইলের এক্সটেনশন দেখে PDF/Word/ZIP ধরে।

---

## Related

- Video offline: [`LESSON_OFFLINE_DOWNLOAD_STOREFRONT_API.md`](./LESSON_OFFLINE_DOWNLOAD_STOREFRONT_API.md)
- Master API: [`MINAR_ACADEMY_STOREFRONT_API.md`](./MINAR_ACADEMY_STOREFRONT_API.md)
