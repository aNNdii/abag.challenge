create table exchange_rates_provider
(
	id int auto_increment
		primary key,
	name varchar(255) not null
);

insert into exchange_rates_provider (name) values ('Bittrex');

create table exchange_rates
(
	id bigint auto_increment
		primary key,
	market varchar(20) not null,
	high decimal(20,8) null,
	low decimal(20,8) null,
	volume decimal(20,8) null,
	timestamp datetime null,
	provider_id int not null,
	constraint exchange_rates_exchange_rates_provider_provider_id_fk
		foreign key (provider_id) references exchange_rates_provider (id)
);

create index exchange_rates_market_timestamp_index
	on exchange_rates (market, timestamp);

