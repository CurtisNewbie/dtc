# API Endpoints

## Contents

- [POST /ticket/create](#post-ticketcreate)
- [POST /ticket/status](#post-ticketstatus)
- [POST /ticket/update](#post-ticketupdate)
- [GET /ticket/list](#get-ticketlist)
- [GET /ticket/deleted](#get-ticketdeleted)
- [POST /ticket/delete](#post-ticketdelete)
- [POST /ticket/restore](#post-ticketrestore)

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
