create extension if not exists vector;

create table documents (
  id uuid primary key default gen_random_uuid(),
  name text not null,
  created_at timestamptz default now()
);

create table chunks (
  id bigserial primary key,
  document_id uuid references documents(id) on delete cascade,
  page int,
  content text not null,
  embedding vector(768)
);

create index on chunks using hnsw (embedding vector_cosine_ops);

alter table documents
  add column status varchar(10) not null default 'processing'
  constraint documents_status_check check (status in ('processing', 'ready', 'failed'));

alter table chunks
  add column chunk_index int not null default 0;

alter table chunks
  add constraint chunks_doc_index_unique unique (document_id, chunk_index);

alter table chunks
  add column search_vector tsvector
  generated always as (to_tsvector('english', content)) stored;

create index chunks_search_idx on chunks using gin (search_vector);