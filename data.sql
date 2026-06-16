-- data_full.sql
-- Includes SYSTEM user, BANK_RESERVE account, executives, clients, accounts, transfers and sample ledger records.

INSERT INTO users (id,email,first_name,last_name,password_hash,created_at,active,role) VALUES
(1,'system@bank.local','System','Account','NO_LOGIN',now(),true,'SYSTEM'),
(1001,'exec1@bank.local','Alice','Executive','HASH',now(),true,'EXECUTIVE'),
(1002,'exec2@bank.local','Bob','Executive','HASH',now(),true,'EXECUTIVE'),
(1101,'client1@bank.local','John','Smith','HASH',now(),true,'CLIENT'),
(1102,'client2@bank.local','Mary','Jones','HASH',now(),true,'CLIENT'),
(1103,'client3@bank.local','David','Brown','HASH',now(),true,'CLIENT'),
(1104,'client4@bank.local','Emma','Davis','HASH',now(),true,'CLIENT'),
(1105,'client5@bank.local','Chris','Wilson','HASH',now(),true,'CLIENT'),
(1106,'client6@bank.local','Olivia','Taylor','HASH',now(),false,'CLIENT'),
(1107,'client7@bank.local','James','Moore','HASH',now(),true,'CLIENT'),
(1108,'client8@bank.local','Sophia','White','HASH',now(),true,'CLIENT');

INSERT INTO accounts (id,account_number,user_id,balance,status,status_message,created_at,type) VALUES
(100,'BANK_RESERVE',1,100000000,'ACTIVE','Internal reserve account',now(),'INTERNAL'),
(2001,'CHK-1101-A',1101,150000,'ACTIVE',NULL,now(),'CHECKING'),
(2002,'CHK-1101-B',1101,50000,'BLOCKED',NULL,now(),'CHECKING'),
(2010,'CHK-1102-A',1102,80000,'ACTIVE',NULL,now(),'CHECKING'),
(2011,'CHK-1102-B',1102,120000,'ACTIVE',NULL,now(),'CHECKING'),
(2020,'CHK-1103-A',1103,95000,'ACTIVE',NULL,now(),'CHECKING'),
(2021,'CHK-1103-B',1103,40000,'BLOCKED',NULL,now(),'CHECKING'),
(2030,'CHK-1104-A',1104,30000,'ACTIVE',NULL,now(),'CHECKING'),
(2040,'CHK-1105-A',1105,70000,'ACTIVE',NULL,now(),'CHECKING'),
(2050,'CHK-1107-A',1107,60000,'ACTIVE',NULL,now(),'CHECKING'),
(2051,'CHK-1107-B',1107,20000,'ACTIVE',NULL,now(),'CHECKING'),
(2060,'CHK-1108-A',1108,90000,'ACTIVE',NULL,now(),'CHECKING'),
(2061,'CHK-1108-B',1108,10000,'ACTIVE',NULL,now(),'CHECKING');

-- Transfers
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3001,2010,2020,1000,'Wire 1','COMPLETED',now(),'MOBILE',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3002,2011,2030,2000,'Wire 2','COMPLETED',now(),'WEB',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3003,2020,2040,3000,'Wire 3','COMPLETED',now(),'MOBILE',1103);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3004,2030,2050,4000,'Wire 4','COMPLETED',now(),'WEB',1104);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3005,2040,2060,5000,'Wire 5','COMPLETED',now(),'MOBILE',1105);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3006,2050,2061,6000,'Wire 6','COMPLETED',now(),'WEB',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3007,2051,2001,7000,'Wire 7','COMPLETED',now(),'MOBILE',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3008,2060,2011,8000,'Wire 8','COMPLETED',now(),'WEB',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3009,2061,2021,9000,'Wire 9','COMPLETED',now(),'MOBILE',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3010,2001,2010,10000,'Wire 10','COMPLETED',now(),'WEB',1101);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3011,2010,2020,11000,'Wire 11','COMPLETED',now(),'MOBILE',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3012,2011,2030,12000,'Wire 12','COMPLETED',now(),'WEB',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3013,2020,2040,13000,'Wire 13','COMPLETED',now(),'MOBILE',1103);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3014,2030,2050,14000,'Wire 14','COMPLETED',now(),'WEB',1104);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3015,2040,2060,15000,'Wire 15','COMPLETED',now(),'MOBILE',1105);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3016,2050,2061,16000,'Wire 16','COMPLETED',now(),'WEB',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3017,2051,2001,17000,'Wire 17','COMPLETED',now(),'MOBILE',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3018,2060,2011,18000,'Wire 18','COMPLETED',now(),'WEB',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3019,2061,2021,19000,'Wire 19','COMPLETED',now(),'MOBILE',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3020,2001,2010,20000,'Wire 20','COMPLETED',now(),'WEB',1101);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3021,2010,2020,21000,'Wire 21','PENDING',now(),'MOBILE',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3022,2011,2030,22000,'Wire 22','PENDING',now(),'WEB',1102);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3023,2020,2040,23000,'Wire 23','PENDING',now(),'MOBILE',1103);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3024,2030,2050,24000,'Wire 24','PENDING',now(),'WEB',1104);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3025,2040,2060,25000,'Wire 25','PENDING',now(),'MOBILE',1105);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3026,2050,2061,26000,'Wire 26','FAILED',now(),'WEB',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3027,2051,2001,27000,'Wire 27','FAILED',now(),'MOBILE',1107);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3028,2060,2011,28000,'Wire 28','FAILED',now(),'WEB',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3029,2061,2021,29000,'Wire 29','FAILED',now(),'MOBILE',1108);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3030,2001,2010,30000,'Wire 30','FAILED',now(),'WEB',1101);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3031,100,2001,46500,'Deposit 31','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3032,100,2010,48000,'Deposit 32','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3033,100,2020,49500,'Deposit 33','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3034,100,2030,51000,'Deposit 34','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3035,100,2040,52500,'Deposit 35','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3036,100,2050,54000,'Deposit 36','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3037,100,2060,55500,'Deposit 37','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3038,100,2061,57000,'Deposit 38','PENDING',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3039,100,2021,58500,'Deposit 39','PENDING',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3040,100,2002,60000,'Deposit 40','PENDING',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3041,2001,100,49200,'Withdrawal 41','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3042,2010,100,50400,'Withdrawal 42','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3043,2020,100,51600,'Withdrawal 43','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3044,2030,100,52800,'Withdrawal 44','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3045,2040,100,54000,'Withdrawal 45','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3046,2050,100,55200,'Withdrawal 46','COMPLETED',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3047,2060,100,56400,'Withdrawal 47','COMPLETED',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3048,2061,100,57600,'Withdrawal 48','PENDING',now(),'BRANCH',1002);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3049,2021,100,58800,'Withdrawal 49','PENDING',now(),'BRANCH',1001);
INSERT INTO transfers (id,from_account_id,to_account_id,amount,reference,status,created_at,channel,created_by_id) VALUES (3050,2002,100,60000,'Withdrawal 50','PENDING',now(),'BRANCH',1002);

-- Ledger records for completed transfers
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4001,2001,3001,'TRANSFER_OUT',1000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4002,2010,3001,'TRANSFER_IN',1000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4003,2001,3002,'TRANSFER_OUT',2000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4004,2010,3002,'TRANSFER_IN',2000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4005,2001,3003,'TRANSFER_OUT',3000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4006,2010,3003,'TRANSFER_IN',3000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4007,2001,3004,'TRANSFER_OUT',4000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4008,2010,3004,'TRANSFER_IN',4000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4009,2001,3005,'TRANSFER_OUT',5000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4010,2010,3005,'TRANSFER_IN',5000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4011,2001,3006,'TRANSFER_OUT',6000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4012,2010,3006,'TRANSFER_IN',6000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4013,2001,3007,'TRANSFER_OUT',7000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4014,2010,3007,'TRANSFER_IN',7000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4015,2001,3008,'TRANSFER_OUT',8000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4016,2010,3008,'TRANSFER_IN',8000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4017,2001,3009,'TRANSFER_OUT',9000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4018,2010,3009,'TRANSFER_IN',9000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4019,2001,3010,'TRANSFER_OUT',10000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4020,2010,3010,'TRANSFER_IN',10000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4021,2001,3011,'TRANSFER_OUT',11000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4022,2010,3011,'TRANSFER_IN',11000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4023,2001,3012,'TRANSFER_OUT',12000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4024,2010,3012,'TRANSFER_IN',12000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4025,2001,3013,'TRANSFER_OUT',13000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4026,2010,3013,'TRANSFER_IN',13000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4027,2001,3014,'TRANSFER_OUT',14000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4028,2010,3014,'TRANSFER_IN',14000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4029,2001,3015,'TRANSFER_OUT',15000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4030,2010,3015,'TRANSFER_IN',15000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4031,2001,3016,'TRANSFER_OUT',16000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4032,2010,3016,'TRANSFER_IN',16000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4033,2001,3017,'TRANSFER_OUT',17000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4034,2010,3017,'TRANSFER_IN',17000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4035,2001,3018,'TRANSFER_OUT',18000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4036,2010,3018,'TRANSFER_IN',18000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4037,2001,3019,'TRANSFER_OUT',19000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4038,2010,3019,'TRANSFER_IN',19000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4039,2001,3020,'TRANSFER_OUT',20000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4040,2010,3020,'TRANSFER_IN',20000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4041,2010,3021,'DEPOSIT',76500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4042,2010,3022,'DEPOSIT',78000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4043,2010,3023,'DEPOSIT',79500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4044,2010,3024,'DEPOSIT',81000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4045,2010,3025,'DEPOSIT',82500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4046,2010,3026,'DEPOSIT',84000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4047,2010,3027,'DEPOSIT',85500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4048,2010,3028,'DEPOSIT',87000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4049,2010,3029,'DEPOSIT',88500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4050,2010,3030,'DEPOSIT',90000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4051,2010,3031,'DEPOSIT',91500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4052,2010,3032,'DEPOSIT',93000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4053,2010,3033,'DEPOSIT',94500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4054,2010,3034,'DEPOSIT',96000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4055,2010,3035,'DEPOSIT',97500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4056,2010,3036,'DEPOSIT',99000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount, balance_before,balance_after,created_at) VALUES (4057,2010,3037,'DEPOSIT',100500,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4058,2010,3038,'WITHDRAWAL',93600,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4059,2010,3039,'WITHDRAWAL',94800,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4060,2010,3040,'WITHDRAWAL',96000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4061,2010,3041,'WITHDRAWAL',97200,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4062,2010,3042,'WITHDRAWAL',98400,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4063,2010,3043,'WITHDRAWAL',99600,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4064,2010,3044,'WITHDRAWAL',100800,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4065,2010,3045,'WITHDRAWAL',102000,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4066,2010,3046,'WITHDRAWAL',103200,0,0,now());
INSERT INTO transactions (id,account_id,transfer_id,type,amount,balance_before,balance_after,created_at) VALUES (4067,2010,3047,'WITHDRAWAL',104400,0,0,now());