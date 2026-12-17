package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"bankcore/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var ErrNotFound=errors.New("not found")
var ErrInsufficient=errors.New("insufficient funds")
var ErrForbidden=errors.New("account access denied")
var ErrConflict=errors.New("idempotency key conflict")

type Repository struct { DB *pgxpool.Pool }
func New(db *pgxpool.Pool)*Repository{return &Repository{DB:db}}

func (r *Repository) CreateCustomer(ctx context.Context,name,email,password string)(models.Customer,error){
	hash,err:=bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost);if err!=nil{return models.Customer{},err}
	var c models.Customer
	err=r.DB.QueryRow(ctx,`INSERT INTO customers(full_name,email,password_hash) VALUES($1,$2,$3) RETURNING id,full_name,email,role,created_at`,name,email,string(hash)).Scan(&c.ID,&c.FullName,&c.Email,&c.Role,&c.CreatedAt)
	return c,err
}
func (r *Repository) Authenticate(ctx context.Context,email,password string)(models.Customer,error){
	var c models.Customer;var hash string
	err:=r.DB.QueryRow(ctx,`SELECT id,full_name,email,role,created_at,password_hash FROM customers WHERE email=$1`,email).Scan(&c.ID,&c.FullName,&c.Email,&c.Role,&c.CreatedAt,&hash)
	if err!=nil{return c,ErrNotFound}
	if bcrypt.CompareHashAndPassword([]byte(hash),[]byte(password))!=nil{return c,ErrNotFound}
	return c,nil
}
func (r *Repository) CreateAccount(ctx context.Context,customerID,kind string)(models.Account,error){
	var a models.Account
	num:="BC"+time.Now().Format("060102")+uuid.NewString()[:8]
	err:=r.DB.QueryRow(ctx,`INSERT INTO accounts(customer_id,account_number,account_type) VALUES($1,$2,$3) RETURNING id,customer_id,account_number,account_type,currency,balance::text,status,created_at`,customerID,num,kind).Scan(&a.ID,&a.CustomerID,&a.AccountNumber,&a.AccountType,&a.Currency,&a.Balance,&a.Status,&a.CreatedAt)
	return a,err
}
func (r *Repository) Accounts(ctx context.Context,customerID string,admin bool)([]models.Account,error){
	q:=`SELECT id,customer_id,account_number,account_type,currency,balance::text,status,created_at FROM accounts`
	args:=[]any{}
	if !admin {q+=` WHERE customer_id=$1`;args=append(args,customerID)}
	q+=` ORDER BY created_at DESC`
	rows,err:=r.DB.Query(ctx,q,args...);if err!=nil{return nil,err};defer rows.Close()
	out:=[]models.Account{}
	for rows.Next(){var a models.Account;if err:=rows.Scan(&a.ID,&a.CustomerID,&a.AccountNumber,&a.AccountType,&a.Currency,&a.Balance,&a.Status,&a.CreatedAt);err!=nil{return nil,err};out=append(out,a)}
	return out,rows.Err()
}
func (r *Repository) Deposit(ctx context.Context,customerID,accountID string,amount float64)(models.Account,error){
	if amount<=0||math.IsNaN(amount)||math.IsInf(amount,0){return models.Account{},fmt.Errorf("amount must be positive")}
	var a models.Account
	err:=r.DB.QueryRow(ctx,`UPDATE accounts SET balance=balance+$1 WHERE id=$2 AND customer_id=$3 AND status='active' RETURNING id,customer_id,account_number,account_type,currency,balance::text,status,created_at`,amount,accountID,customerID).Scan(&a.ID,&a.CustomerID,&a.AccountNumber,&a.AccountType,&a.Currency,&a.Balance,&a.Status,&a.CreatedAt)
	if err==pgx.ErrNoRows{return a,ErrNotFound};return a,err
}
func (r *Repository) Transfer(ctx context.Context,customerID,fromID,toID,idem string,amount float64,description string)(models.Transfer,bool,error){
	if amount<=0||math.IsNaN(amount)||math.IsInf(amount,0)||fromID==toID{return models.Transfer{},false,fmt.Errorf("invalid transfer")}
	tx,err:=r.DB.Begin(ctx);if err!=nil{return models.Transfer{},false,err};defer tx.Rollback(ctx)
	// Lock the idempotency scope so simultaneous retries cannot both proceed.
	_,err=tx.Exec(ctx,`SELECT pg_advisory_xact_lock(hashtext($1), hashtext($2))`,customerID,idem)
	if err!=nil{return models.Transfer{},false,err}
	var existing []byte
	err=tx.QueryRow(ctx,`SELECT response FROM idempotency_keys WHERE customer_id=$1 AND idem_key=$2`,customerID,idem).Scan(&existing)
	if err==nil {var t models.Transfer;if e:=json.Unmarshal(existing,&t);e!=nil{return t,false,e};return t,true,nil}
	if err!=pgx.ErrNoRows{return models.Transfer{},false,err}
	first,second:=fromID,toID;if first>second{first,second=second,first}
	rows,err:=tx.Query(ctx,`SELECT id,customer_id,status FROM accounts WHERE id IN ($1,$2) ORDER BY id FOR UPDATE`,first,second)
	if err!=nil{return models.Transfer{},false,err}
	owners:=map[string]string{};statuses:=map[string]string{}
	for rows.Next(){var id,owner,status string;if e:=rows.Scan(&id,&owner,&status);e!=nil{rows.Close();return models.Transfer{},false,e};owners[id]=owner;statuses[id]=status}
	rows.Close()
	if owners[fromID]==""||owners[toID]==""{return models.Transfer{},false,ErrNotFound}
	if owners[fromID]!=customerID{return models.Transfer{},false,ErrForbidden}
	if statuses[fromID]!="active"||statuses[toID]!="active"{return models.Transfer{},false,fmt.Errorf("both accounts must be active")}
	var fromBalance float64
	err=tx.QueryRow(ctx,`SELECT balance::float8 FROM accounts WHERE id=$1`,fromID).Scan(&fromBalance);if err!=nil{return models.Transfer{},false,err}
	if fromBalance+0.000001<amount{return models.Transfer{},false,ErrInsufficient}
	_,err=tx.Exec(ctx,`UPDATE accounts SET balance=balance-$1 WHERE id=$2`,amount,fromID);if err!=nil{return models.Transfer{},false,err}
	_,err=tx.Exec(ctx,`UPDATE accounts SET balance=balance+$1 WHERE id=$2`,amount,toID);if err!=nil{return models.Transfer{},false,err}
	t:=models.Transfer{ID:uuid.NewString(),FromAccount:fromID,ToAccount:toID,Amount:strconv.FormatFloat(amount,'f',2,64),Currency:"INR",Status:"completed",Reference:"BCX-"+uuid.NewString(),Description:description,CreatedAt:time.Now().UTC()}
	_,err=tx.Exec(ctx,`INSERT INTO transfers(id,from_account,to_account,amount,currency,status,reference,description) VALUES($1,$2,$3,$4,'INR','completed',$5,$6)`,t.ID,fromID,toID,amount,t.Reference,description);if err!=nil{return models.Transfer{},false,err}
	_,err=tx.Exec(ctx,`INSERT INTO ledger_entries(transfer_id,account_id,entry_type,amount) VALUES($1,$2,'debit',$3),($1,$4,'credit',$3)`,t.ID,fromID,amount,toID);if err!=nil{return models.Transfer{},false,err}
	response,err:=json.Marshal(t);if err!=nil{return models.Transfer{},false,err}
	_,err=tx.Exec(ctx,`INSERT INTO idempotency_keys(customer_id,idem_key,response) VALUES($1,$2,$3)`,customerID,idem,response);if err!=nil{return models.Transfer{},false,err}
	_,err=tx.Exec(ctx,`INSERT INTO audit_logs(actor_id,action,entity_type,entity_id,metadata) VALUES($1,'transfer.completed','transfer',$2,$3)`,customerID,t.ID,response);if err!=nil{return models.Transfer{},false,err}
	if err=tx.Commit(ctx);err!=nil{return models.Transfer{},false,err}
	return t,false,nil
}
func (r *Repository) Transactions(ctx context.Context,customerID,accountID string,admin bool)([]models.Transfer,error){
	if !admin {var owner string;err:=r.DB.QueryRow(ctx,`SELECT customer_id FROM accounts WHERE id=$1`,accountID).Scan(&owner);if err!=nil{return nil,ErrNotFound};if owner!=customerID{return nil,ErrForbidden}}
	rows,err:=r.DB.Query(ctx,`SELECT id,from_account,to_account,amount::text,currency,status,reference,description,created_at FROM transfers WHERE from_account=$1 OR to_account=$1 ORDER BY created_at DESC LIMIT 100`,accountID)
	if err!=nil{return nil,err};defer rows.Close();out:=[]models.Transfer{}
	for rows.Next(){var t models.Transfer;if e:=rows.Scan(&t.ID,&t.FromAccount,&t.ToAccount,&t.Amount,&t.Currency,&t.Status,&t.Reference,&t.Description,&t.CreatedAt);e!=nil{return nil,e};out=append(out,t)}
	return out,rows.Err()
}
