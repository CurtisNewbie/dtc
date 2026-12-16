# API Endpoints

## Contents

- [POST /edit-draft/ticket/save](#post-edit-draftticketsave)
- [GET /edit-draft/ticket](#get-edit-draftticket)
- [POST /edit-draft/ticket/discard](#post-edit-draftticketdiscard)
- [GET /edit-draft/ticket/list](#get-edit-draftticketlist)
- [POST /edit-draft/new/save](#post-edit-draftnewsave)
- [GET /edit-draft/new/list](#get-edit-draftnewlist)
- [POST /edit-draft/new/discard](#post-edit-draftnewdiscard)
- [GET /home-option/list](#get-home-optionlist)
- [POST /home-option/create](#post-home-optioncreate)
- [POST /home-option/update](#post-home-optionupdate)
- [POST /home-option/delete](#post-home-optiondelete)
- [GET /ticket/events](#get-ticketevents)
- [POST /ticket/create](#post-ticketcreate)
- [POST /ticket/status](#post-ticketstatus)
- [POST /ticket/update](#post-ticketupdate)
- [POST /ticket/comment](#post-ticketcomment)
- [GET /ticket/comments](#get-ticketcomments)
- [GET /ticket/list](#get-ticketlist)
- [GET /ticket/deleted](#get-ticketdeleted)
- [POST /ticket/delete](#post-ticketdelete)
- [POST /ticket/restore](#post-ticketrestore)

## POST /edit-draft/ticket/save

- Description: Save an existing ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
    - "ticketId": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "editedAt": (int64) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (TicketEditEntry) response data
      - "recordId": (string) 
      - "ticketId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "editedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/ticket/save' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","editedAt":0,"home":"","recordId":"","ticketId":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SaveTicketEditReq struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	EditedAt int64 `json:"editedAt"`
  }

  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	EditedAt int64 `json:"editedAt"`
  }

  // Save an existing ticket's unsaved edit
  func SaveTicketEdit(rail miso.Rail, req SaveTicketEditReq) (TicketEditEntry, error) {
  	var res miso.GnResp[TicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/save", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat TicketEditEntry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SaveTicketEditReq {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    editedAt?: number;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: TicketEditEntry;
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    editedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  saveTicketEdit() {
    let req: SaveTicketEditReq | null = null;
    this.http.post<any>(`/dtc/edit-draft/ticket/save`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: TicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/ticket

- Description: Get an existing ticket's unsaved edit
- Query Parameter:
  - "ticketId": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (*editdraft.TicketEditEntry) response data
      - "recordId": (string) 
      - "ticketId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "editedAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/ticket?ticketId='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	EditedAt int64 `json:"editedAt"`
  }

  // Get an existing ticket's unsaved edit
  func GetTicketEdit(rail miso.Rail, ticketId string) (*TicketEditEntry, error) {
  	var res miso.GnResp[*TicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket", "dtc").
  		AddQuery("ticketId", ticketId).
  		Get().
  		Json(&res)
  	if err != nil {
  		return nil, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: TicketEditEntry;
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    editedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  getTicketEdit() {
    let ticketId: any | null = null;
    this.http.get<any>(`/dtc/edit-draft/ticket?ticketId=${ticketId}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: TicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/ticket/discard

- Description: Discard an existing ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/ticket/discard' \
    -H 'Content-Type: application/json' \
    -d '{"recordId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DiscardTicketEditReq struct {
  	RecordId string `json:"recordId"`
  }

  type EmptyRes struct {
  }

  // Discard an existing ticket's unsaved edit
  func DiscardTicketEdit(rail miso.Rail, req DiscardTicketEditReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/discard", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DiscardTicketEditReq {
    recordId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  discardTicketEdit() {
    let req: DiscardTicketEditReq | null = null;
    this.http.post<any>(`/dtc/edit-draft/ticket/discard`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/ticket/list

- Description: List existing ticket unsaved edits
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketEditsRes) response data
      - "edits": ([]editdraft.TicketEditEntry) 
        - "recordId": (string) 
        - "ticketId": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "editedAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/ticket/list'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketEditsRes struct {
  	Edits []TicketEditEntry `json:"edits"`
  }

  type TicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	TicketId string `json:"ticketId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	EditedAt int64 `json:"editedAt"`
  }

  // List existing ticket unsaved edits
  func ListTicketEdits(rail miso.Rail) (ListTicketEditsRes, error) {
  	var res miso.GnResp[ListTicketEditsRes]
  	err := miso.NewDynClient(rail, "/edit-draft/ticket/list", "dtc").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketEditsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketEditsRes;
  }

  export interface ListTicketEditsRes {
    edits?: TicketEditEntry[];
  }

  export interface TicketEditEntry {
    recordId?: string;
    ticketId?: string;
    title?: string;
    home?: string;
    description?: string;
    editedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTicketEdits() {
    this.http.get<any>(`/dtc/edit-draft/ticket/list`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketEditsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/new/save

- Description: Save a new ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "status": (string) 
    - "editedAt": (int64) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (NewTicketEditEntry) response data
      - "recordId": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "editedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/new/save' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","editedAt":0,"home":"","recordId":"","status":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type SaveNewTicketEditReq struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	EditedAt int64 `json:"editedAt"`
  }

  type NewTicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	EditedAt int64 `json:"editedAt"`
  }

  // Save a new ticket's unsaved edit
  func SaveNewTicketEdit(rail miso.Rail, req SaveNewTicketEditReq) (NewTicketEditEntry, error) {
  	var res miso.GnResp[NewTicketEditEntry]
  	err := miso.NewDynClient(rail, "/edit-draft/new/save", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat NewTicketEditEntry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface SaveNewTicketEditReq {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    editedAt?: number;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: NewTicketEditEntry;
  }

  export interface NewTicketEditEntry {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    editedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  saveNewTicketEdit() {
    let req: SaveNewTicketEditReq | null = null;
    this.http.post<any>(`/dtc/edit-draft/new/save`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: NewTicketEditEntry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /edit-draft/new/list

- Description: List new ticket unsaved edits
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListNewTicketEditsRes) response data
      - "edits": ([]editdraft.NewTicketEditEntry) 
        - "recordId": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "editedAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/edit-draft/new/list'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListNewTicketEditsRes struct {
  	Edits []NewTicketEditEntry `json:"edits"`
  }

  type NewTicketEditEntry struct {
  	RecordId string `json:"recordId"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	EditedAt int64 `json:"editedAt"`
  }

  // List new ticket unsaved edits
  func ListNewTicketEdits(rail miso.Rail) (ListNewTicketEditsRes, error) {
  	var res miso.GnResp[ListNewTicketEditsRes]
  	err := miso.NewDynClient(rail, "/edit-draft/new/list", "dtc").
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListNewTicketEditsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListNewTicketEditsRes;
  }

  export interface ListNewTicketEditsRes {
    edits?: NewTicketEditEntry[];
  }

  export interface NewTicketEditEntry {
    recordId?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    editedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listNewTicketEdits() {
    this.http.get<any>(`/dtc/edit-draft/new/list`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListNewTicketEditsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /edit-draft/new/discard

- Description: Discard a new ticket's unsaved edit
- JSON Request:
    - "recordId": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (EmptyRes) response data
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/edit-draft/new/discard' \
    -H 'Content-Type: application/json' \
    -d '{"recordId":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type DiscardNewTicketEditReq struct {
  	RecordId string `json:"recordId"`
  }

  type EmptyRes struct {
  }

  // Discard a new ticket's unsaved edit
  func DiscardNewTicketEdit(rail miso.Rail, req DiscardNewTicketEditReq) (EmptyRes, error) {
  	var res miso.GnResp[EmptyRes]
  	err := miso.NewDynClient(rail, "/edit-draft/new/discard", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat EmptyRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface DiscardNewTicketEditReq {
    recordId?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: EmptyRes;               // response data
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  discardNewTicketEdit() {
    let req: DiscardNewTicketEditReq | null = null;
    this.http.post<any>(`/dtc/edit-draft/new/discard`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: EmptyRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /home-option/list

- Description: List active Home Options, paged and searched
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListHomeOptionRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "maxNameLen": (int) 
      - "homeOptions": ([]homeoption.Entry) 
        - "id": (string) 
        - "name": (string) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/home-option/list?page=&size=&q='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListHomeOptionRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	MaxNameLen int `json:"maxNameLen"`
  	HomeOptions []Entry `json:"homeOptions"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // List active Home Options, paged and searched
  func ListHomeOptions(rail miso.Rail, page string, size string, q string) (ListHomeOptionRes, error) {
  	var res miso.GnResp[ListHomeOptionRes]
  	err := miso.NewDynClient(rail, "/home-option/list", "dtc").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListHomeOptionRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListHomeOptionRes;
  }

  export interface ListHomeOptionRes {
    page?: number;
    size?: number;
    total?: number;
    maxNameLen?: number;
    homeOptions?: Entry[];
  }

  export interface Entry {
    id?: string;
    name?: string;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listHomeOptions() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    this.http.get<any>(`/dtc/home-option/list?page=${page}&size=${size}&q=${q}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListHomeOptionRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/create

- Description: Create a Home Option
- JSON Request:
    - "name": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/create' \
    -H 'Content-Type: application/json' \
    -d '{"name":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CreateHomeOptionReq struct {
  	Name string `json:"name"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Create a Home Option
  func CreateHomeOption(rail miso.Rail, req CreateHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/create", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CreateHomeOptionReq {
    name?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  createHomeOption() {
    let req: CreateHomeOptionReq | null = null;
    this.http.post<any>(`/dtc/home-option/create`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/update

- Description: Rename an active Home Option
- JSON Request:
    - "id": (string) 
    - "name": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/update' \
    -H 'Content-Type: application/json' \
    -d '{"id":"","name":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type UpdateHomeOptionReq struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Rename an active Home Option
  func UpdateHomeOption(rail miso.Rail, req UpdateHomeOptionReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/update", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface UpdateHomeOptionReq {
    id?: string;
    name?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  updateHomeOption() {
    let req: UpdateHomeOptionReq | null = null;
    this.http.post<any>(`/dtc/home-option/update`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /home-option/delete

- Description: Delete a Home Option
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "name": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/home-option/delete' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type HomeOptionIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Name string `json:"name"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  }

  // Delete a Home Option
  func DeleteHomeOption(rail miso.Rail, req HomeOptionIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/home-option/delete", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface HomeOptionIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    name?: string;
    createdAt?: number;
    updatedAt?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  deleteHomeOption() {
    let req: HomeOptionIDReq | null = null;
    this.http.post<any>(`/dtc/home-option/delete`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/events

- Description: Stream Ticket change signals
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/events'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  // Stream Ticket change signals
  func TicketEvents(rail miso.Rail) error {
  	var res miso.GnResp[any]
  	err := miso.NewDynClient(rail, "/ticket/events", "dtc").
  		Get().
  		Json(&res)
  	if err != nil {
  		return err
  	}
  	return nil
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  ticketEvents() {
    this.http.get<any>(`/dtc/ticket/events`)
      .subscribe({
        next: () => {
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/create

- Description: Create a ticket in draft or ready
- JSON Request:
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
    - "status": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/create' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","home":"","status":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CreateTicketReq struct {
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // Create a ticket in draft or ready
  func CreateTicket(rail miso.Rail, req CreateTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/create", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CreateTicketReq {
    title?: string;
    home?: string;
    description?: string;
    status?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  createTicket() {
    let req: CreateTicketReq | null = null;
    this.http.post<any>(`/dtc/ticket/create`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/status

- Description: Move a ticket to another status
- JSON Request:
    - "id": (string) 
    - "status": (string) 
    - "remark": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/status' \
    -H 'Content-Type: application/json' \
    -d '{"id":"","remark":"","status":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type StatusTicketReq struct {
  	RecordId string `json:"id"`
  	Status string `json:"status"`
  	Remark string `json:"remark"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // Move a ticket to another status
  func StatusTicket(rail miso.Rail, req StatusTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/status", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface StatusTicketReq {
    id?: string;
    status?: string;
    remark?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  statusTicket() {
    let req: StatusTicketReq | null = null;
    this.http.post<any>(`/dtc/ticket/status`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/update

- Description: Edit a ticket title, home and description
- JSON Request:
    - "id": (string) 
    - "title": (string) 
    - "home": (string) 
    - "description": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/update' \
    -H 'Content-Type: application/json' \
    -d '{"description":"","home":"","id":"","title":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type UpdateTicketReq struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // Edit a ticket title, home and description
  func UpdateTicket(rail miso.Rail, req UpdateTicketReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/update", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface UpdateTicketReq {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  updateTicket() {
    let req: UpdateTicketReq | null = null;
    this.http.post<any>(`/dtc/ticket/update`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/comment

- Description: Append a comment to a ticket
- JSON Request:
    - "id": (string) 
    - "content": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Comment) response data
      - "content": (string) 
      - "time": (int64) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/comment' \
    -H 'Content-Type: application/json' \
    -d '{"content":"","id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type CommentTicketReq struct {
  	RecordId string `json:"id"`
  	Content string `json:"content"`
  }

  type Comment struct {
  	Content string `json:"content"`
  	Time atom.Time `json:"time"`
  }

  // Append a comment to a ticket
  func CommentTicket(rail miso.Rail, req CommentTicketReq) (Comment, error) {
  	var res miso.GnResp[Comment]
  	err := miso.NewDynClient(rail, "/ticket/comment", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Comment
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface CommentTicketReq {
    id?: string;
    content?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Comment;
  }

  export interface Comment {
    content?: string;
    time?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  commentTicket() {
    let req: CommentTicketReq | null = null;
    this.http.post<any>(`/dtc/ticket/comment`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Comment = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/comments

- Description: List a ticket's comments, newest first
- Query Parameter:
  - "id": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketCommentsRes) response data
      - "comments": ([]ticket.Comment) 
        - "content": (string) 
        - "time": (int64) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/comments?id='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketCommentsRes struct {
  	Comments []Comment `json:"comments"`
  }

  type Comment struct {
  	Content string `json:"content"`
  	Time atom.Time `json:"time"`
  }

  // List a ticket's comments, newest first
  func ListTicketComments(rail miso.Rail, id string) (ListTicketCommentsRes, error) {
  	var res miso.GnResp[ListTicketCommentsRes]
  	err := miso.NewDynClient(rail, "/ticket/comments", "dtc").
  		AddQuery("id", id).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketCommentsRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketCommentsRes;
  }

  export interface ListTicketCommentsRes {
    comments?: Comment[];
  }

  export interface Comment {
    content?: string;
    time?: number;
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTicketComments() {
    let id: any | null = null;
    this.http.get<any>(`/dtc/ticket/comments?id=${id}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketCommentsRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/list

- Description: List tickets, paged and filtered
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
  - "home": 
  - "status": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "statuses": ([]ticket.Status) 
        - "value": (string) 
        - "label": (string) 
        - "creatable": (bool) 
        - "remark": (bool) 
      - "maxTitleLen": (int) 
      - "maxHomeLen": (int) 
      - "tickets": ([]ticket.Entry) 
        - "id": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "followedRemark": (string) 
        - "doneRemark": (string) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
        - "editable": (bool) 
        - "deletable": (bool) 
        - "restorable": (bool) 
        - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/list?page=&size=&q=&home=&status='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Statuses []Status `json:"statuses"`
  	MaxTitleLen int `json:"maxTitleLen"`
  	MaxHomeLen int `json:"maxHomeLen"`
  	Tickets []Entry `json:"tickets"`
  }

  type Status struct {
  	Value string `json:"value"`
  	Label string `json:"label"`
  	Creatable bool `json:"creatable"`
  	Remark bool `json:"remark"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // List tickets, paged and filtered
  func ListTickets(rail miso.Rail, page string, size string, q string, home string, status string) (ListTicketRes, error) {
  	var res miso.GnResp[ListTicketRes]
  	err := miso.NewDynClient(rail, "/ticket/list", "dtc").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		AddQuery("home", home).
  		AddQuery("status", status).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketRes;
  }

  export interface ListTicketRes {
    page?: number;
    size?: number;
    total?: number;
    statuses?: Status[];
    maxTitleLen?: number;
    maxHomeLen?: number;
    tickets?: Entry[];
  }

  export interface Status {
    value?: string;
    label?: string;
    creatable?: boolean;
    remark?: boolean;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listTickets() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    let home: any | null = null;
    let status: any | null = null;
    this.http.get<any>(`/dtc/ticket/list?page=${page}&size=${size}&q=${q}&home=${home}&status=${status}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## GET /ticket/deleted

- Description: List deleted tickets, paged and filtered
- Query Parameter:
  - "page": 
  - "size": 
  - "q": 
  - "home": 
  - "status": 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (ListTicketRes) response data
      - "page": (int) 
      - "size": (int) 
      - "total": (int64) 
      - "statuses": ([]ticket.Status) 
        - "value": (string) 
        - "label": (string) 
        - "creatable": (bool) 
        - "remark": (bool) 
      - "maxTitleLen": (int) 
      - "maxHomeLen": (int) 
      - "tickets": ([]ticket.Entry) 
        - "id": (string) 
        - "title": (string) 
        - "home": (string) 
        - "description": (string) 
        - "status": (string) 
        - "followedRemark": (string) 
        - "doneRemark": (string) 
        - "createdAt": (int64) 
        - "updatedAt": (int64) 
        - "editable": (bool) 
        - "deletable": (bool) 
        - "restorable": (bool) 
        - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X GET 'http://localhost:7788/ticket/deleted?page=&size=&q=&home=&status='
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type ListTicketRes struct {
  	Page int `json:"page"`
  	Size int `json:"size"`
  	Total int64 `json:"total"`
  	Statuses []Status `json:"statuses"`
  	MaxTitleLen int `json:"maxTitleLen"`
  	MaxHomeLen int `json:"maxHomeLen"`
  	Tickets []Entry `json:"tickets"`
  }

  type Status struct {
  	Value string `json:"value"`
  	Label string `json:"label"`
  	Creatable bool `json:"creatable"`
  	Remark bool `json:"remark"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // List deleted tickets, paged and filtered
  func ListDeletedTickets(rail miso.Rail, page string, size string, q string, home string, status string) (ListTicketRes, error) {
  	var res miso.GnResp[ListTicketRes]
  	err := miso.NewDynClient(rail, "/ticket/deleted", "dtc").
  		AddQuery("page", page).
  		AddQuery("size", size).
  		AddQuery("q", q).
  		AddQuery("home", home).
  		AddQuery("status", status).
  		Get().
  		Json(&res)
  	if err != nil {
  		var dat ListTicketRes
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: ListTicketRes;
  }

  export interface ListTicketRes {
    page?: number;
    size?: number;
    total?: number;
    statuses?: Status[];
    maxTitleLen?: number;
    maxHomeLen?: number;
    tickets?: Entry[];
  }

  export interface Status {
    value?: string;
    label?: string;
    creatable?: boolean;
    remark?: boolean;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  listDeletedTickets() {
    let page: any | null = null;
    let size: any | null = null;
    let q: any | null = null;
    let home: any | null = null;
    let status: any | null = null;
    this.http.get<any>(`/dtc/ticket/deleted?page=${page}&size=${size}&q=${q}&home=${home}&status=${status}`)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: ListTicketRes = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/delete

- Description: Delete a ticket
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/delete' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // Delete a ticket
  func DeleteTicket(rail miso.Rail, req TicketIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/delete", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  deleteTicket() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/dtc/ticket/delete`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```

## POST /ticket/restore

- Description: Restore a deleted ticket
- JSON Request:
    - "id": (string) 
- JSON Response:
    - "errorCode": (string) error code
    - "msg": (string) message
    - "error": (bool) whether the request was successful
    - "data": (Entry) response data
      - "id": (string) 
      - "title": (string) 
      - "home": (string) 
      - "description": (string) 
      - "status": (string) 
      - "followedRemark": (string) 
      - "doneRemark": (string) 
      - "createdAt": (int64) 
      - "updatedAt": (int64) 
      - "editable": (bool) 
      - "deletable": (bool) 
      - "restorable": (bool) 
      - "nextStatuses": ([]string) 
- cURL:
  ```sh
  curl -X POST 'http://localhost:7788/ticket/restore' \
    -H 'Content-Type: application/json' \
    -d '{"id":""}'
  ```

- Miso HTTP Client (experimental, demo may not work):
  ```go
  type TicketIDReq struct {
  	RecordId string `json:"id"`
  }

  type Entry struct {
  	RecordId string `json:"id"`
  	Title string `json:"title"`
  	Home string `json:"home"`
  	Description string `json:"description"`
  	Status string `json:"status"`
  	FollowedRemark string `json:"followedRemark"`
  	DoneRemark string `json:"doneRemark"`
  	CreatedAt atom.Time `json:"createdAt"`
  	UpdatedAt atom.Time `json:"updatedAt"`
  	Editable bool `json:"editable"`
  	Deletable bool `json:"deletable"`
  	Restorable bool `json:"restorable"`
  	NextStatuses []string `json:"nextStatuses"`
  }

  // Restore a deleted ticket
  func RestoreTicket(rail miso.Rail, req TicketIDReq) (Entry, error) {
  	var res miso.GnResp[Entry]
  	err := miso.NewDynClient(rail, "/ticket/restore", "dtc").
  		PostJson(req).
  		Json(&res)
  	if err != nil {
  		var dat Entry
  		return dat, err
  	}
  	return res.Data, nil
  }
  ```

- JSON Request / Response Object In TypeScript:
  ```ts
  export interface TicketIDReq {
    id?: string;
  }

  export interface Resp {
    errorCode?: string;            // error code
    msg?: string;                  // message
    error?: boolean;               // whether the request was successful
    data?: Entry;
  }

  export interface Entry {
    id?: string;
    title?: string;
    home?: string;
    description?: string;
    status?: string;
    followedRemark?: string;
    doneRemark?: string;
    createdAt?: number;
    updatedAt?: number;
    editable?: boolean;
    deletable?: boolean;
    restorable?: boolean;
    nextStatuses?: string[];
  }
  ```

- Angular HttpClient Demo:
  ```ts
  import { MatSnackBar } from "@angular/material/snack-bar";
  import { HttpClient } from "@angular/common/http";

  constructor(
    private snackBar: MatSnackBar,
    private http: HttpClient
  ) {}

  restoreTicket() {
    let req: TicketIDReq | null = null;
    this.http.post<any>(`/dtc/ticket/restore`, req)
      .subscribe({
        next: (resp) => {
          if (resp.error) {
            this.snackBar.open(resp.msg, "ok", { duration: 6000 })
            return;
          }
          let dat: Entry = resp.data;
        },
        error: (err) => {
          console.log(err)
          this.snackBar.open("Request failed, unknown error", "ok", { duration: 3000 })
        }
      });
  }
  ```
