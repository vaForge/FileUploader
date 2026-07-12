# Simple File Uploader

### Main Objective 
To Learn/Practise about these simple concepts like : 
- HTTP Multipart Forms
- File I/O
- Security Concepts
    - File size Limits, FileName Sanitization, Type Validation
- Static File Serving , URL routing
---

### These are the CheckPoints in Which I make this simple project

**CheckPoint 1:** 
Simple Main File to create listening port and html file 
<br>
What happens when you click Upload ? <br>
Say you upload a .img/.jpg file, browser doesn't send the filename but also sends a http req that looks like this 
```
POST /upload HTTP/1.1
Headers
--------
Content-Type: multipart/form-data; boundary=abc123

Body
-----
--abc123
Content-Disposition: form-data; name="file"; filename="rand.png"

(binary image bytes...)

--abc123--
```
Contains: fieldname, filename, filetype; so server knows and recieves everything.

>[!NOTE]
> Why not JSON? : It only works for text but files are binary.<br>
> hence browsers use multipart/form-data <br>
> One http request containing several separate pieces

**CheckPoint 2:**
In the upload handler we receive 3 things with r.FormFile() : file,header and err 
- file : opened file stream (not filename/path but contents)
- header : metadata (now the name,size,etc..)
- err : returned err if file isn't uploaded

Normal Flow : 
```
User
  │
  ▼
POST /upload (multipart/form-data)
  │
  ▼
Go handler
  │
  ▼
r.FormFile("file")
  │
  ▼
file │ header │ err
  │
  ▼
header.Filename
```
**CheckPoint 3:**
Made use of go html templates to range query uploads from internal uploads dir and display.<br>
A simple struct for displaying the Files uploaded , Used `os.ReadDir()` for reading and then pass data to struct and exectulte tmplate
<br>
Upload handler Reads form file-> creates file with `os.Create(parenDir + header.Filename)`
uses `io.Copy` to copy the binary to destination file and then finally redirects to /sucess page
``

GET /           POST /upload
   │                │
   ▼                ▼
homeHandler    uploadHandler
   │                │
Read uploads   FormFile → Create → Copy
   │                │
Render          Save to uploads/
                     │
                     ▼
                 303 → GET /
```