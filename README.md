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
```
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
**CheckPoint 4:** Just because the standard library can do something automatically doesn't mean that's how you'll always build it.
> We've used `http.FileServer()` to auto config response before now we write our own downloadHandler

- Suppose filename's cat.png -> browser requests `GET /downad?fle=cat.png` (everything after a /? is called a query string).
- file is key , cat.png is value. Can search multiple values too ex: `/search?q=go&page=2&sort=name`
- Reading query params: `r.URL.Query.Get("file")`
- Regist a new route now (/download)
- http.ServeFile(...) this func 
    + opnes file, determines content types , set http headers, streams file , closes it.
    + No need of manually reading bytes
>[!Note]
Suppose someone visits<br>
/download?file=../../../etc/passwd <br>
What path do we build?
uploads/../../../etc/passwd<br>
We are intentionally leaving path travsersal vulnerability for practise

**CheckPoint 5:**
- Architecture Changed we have handlers/ , models, for better & clean structure 
- Server accepts whatever browser sends, we wanna stop oversized uploads, unwanted file types before they get processed, And the standard way is 
    + Wrap the request body with `http.MaxBytesReader` , then continue with r.FormFile(...) , return `413 Request Entity too large` when file's too big
      + Never trust client, req size
    + Detect the real type from content `http.DetectContentType` checks what the file really is.
    + Reject files outside a small allowlist (implemented with `allowedContentType` map)  
    + Also implemented sanitizeFileName for better path uploads
- filepath.Base blocks path traversal tricks and then we use filepath.Join("uploads",filename)

**CheckPoint 5:**
- Added Delete functionality to remove files from upload folder
- Now comes a real change; we are changing the source of truth for files. We made app scan entire uploads dir for files, now we shall use a meta.json file which contains all meta data: 
    - OgName,storedname,size,type,time
    - using storedname for server and ogname for user display
    - Changed models struct for this json storage
- loadMetadata() reads uploads/meta.json, parses it and returns list of file records
- saveMetadata() does reverse, take in mem slice of filename , write to uplods.json , sorted
- HomeHandler -> loadmetadata -> gets list-> send it to modified template
- UploadHandler -> save real file to disk, create new filemeta loads old list , append new record,saveMetaData()
- Deletehandler remove file from uploads->loads old metadata, remove matching record, saves metadata again

**CheckPoint 6(Big Change):** We are now moving away from all this in-mem & meta.json storage tricks , We migrate to postgres
For that We have few architectural Changes : 
  - Created db pkg handles the how (
    managing the connection pools,lifetimes,idle timeouts, & conn to PostgresSql)
  - The store pkg handles the what (executing fileuploader queries,tables,mapping results to domain models)
  - Please check/revise the files for explanation of Go code for context, pgxpool n other stuff
  - Now the handlers are yet to be rewritten as they still follow old json handling but Here's few issues:
    + Look at any handler say Uploadhander
    + It's responsible for 
    + ```Receive HTTP request,Validate,Detect MIME(type),generate filename, savefile,insert dbrow (if implemented db functionality to handler) , redirect```
    + That's 6 responsiblities (A big no). Handler shud just do convert HTTP <-> Go [nothign else]
  - So I wanna have a new service layer (not just for clean arch) but we finally have business logic.
    - suppose we add many features such as virus scanning, image thumbnails, s3 storage, logging, compression , etc if we keep adding it in any handler those handlers will cross 600+ lines maybe 
    - Instead : 
    ```
    Browser -> UploadHandler -> UploadService.Upload(...)
                                  |
                                  ├────────────┐
                                  v            v
                            FileSystem      Database
    ```
    - Upload handler now is 
     ```go 
    func Uploadhandler(...) {
      ...
      err := uploadService.Upload(...)
      ...
    }
    ```
    Beauty
    - So services would own internall all business logic (validate-> gen filename -> save file -> insert db rec -> return filemeta) handler doesn't know
                                   

**CheckPoint 7(Big Change):** We are now moving away from `meta.json` completely. Metadata now lives inside PostgreSQL while uploaded bytes still remain inside the `uploads/` folder.

* Earlier our application's source of truth was a JSON file.

  * Every upload required : Load Metadata -> Append New Record -> Rewrite Entire JSON file.
  * This works fine for learning but isn't scalable and becomes problematic when multiple requests try to modify the same file.
* Instead we now use PostgreSQL, where each uploaded file corresponds to one row in the `files` table.
* Few new architectural changes:

  * Added a **db** package which handles the **how** of talking to PostgreSQL.

    * Reads `DATABASE_URL`
    * Creates a `pgxpool` connection pool
    * Configures connection lifetime & idle timeout
    * Pings the database before starting the server
    * Exposes a single `DB` instance to the application
  * Added a **store** package which handles the **what**.

    * Owns all SQL queries of the application.
    * Exposes methods like:

      * `ListFiles()`
      * `InsertFile()`
      * `DeleteFileByStoredName()`
      * `EnsureSchema()`
    * Handlers never write SQL directly, they simply call store methods.
* `main.go` also changed a bit:

  * Connects to PostgreSQL during startup.
  * Creates the Store.
  * Ensures the required table exists.
  * Injects the Store into handlers.
* Current Flow (After Handler Migration):

```
Browser -> Handler -> Store -> PostgreSQL
```

* Instead of:

```
HomeHandler -> loadMetadata() -> meta.json
```

We now move towards:
```
HomeHandler -> Store.ListFiles() -> PostgreSQL
UploadHandler->Store.InsertFile()
DeleteHandler -> Store.DeleteFileByStoredName()
```


* The actual uploaded files are still stored inside the `uploads/` directory; only their metadata has been migrated to PostgreSQL. This separation is also how many real-world applications are designed.

