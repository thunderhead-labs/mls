package models 
const Schema = `CREATE TABLE IF NOT EXISTS node(id integer not null primary key, address varchar);
CREATE TABLE IF NOT EXISTS holder(id integer not null primary key, address varchar);
CREATE TABLE IF NOT EXISTS state(id integer not null primary key, height integer not null, prev_rebase_factor text not null, underlying text not null, epoch integer not null, pending_mints text not null, pending_burns text not null);`