# database.py

import json
from turtle import up
from sqlalchemy import (
    create_engine, Column, Integer, String, ForeignKey, Float, DateTime, Boolean, Text, BigInteger
)
from sqlalchemy.orm import declarative_base, sessionmaker, relationship
from sqlalchemy.sql import func
from datetime import datetime
import psycopg2


from config import DATABASE_URL

Base = declarative_base()
# engine = create_engine(DATABASE_URL, connect_args={'check_same_thread': False})
engine = create_engine(DATABASE_URL)
Session = sessionmaker(bind=engine)

class User(Base):
    __tablename__ = 'users'

    id = Column(Integer, primary_key=True)
    telegram_id = Column(Integer, unique=True, nullable=False)
    first_name = Column(String)
    last_name = Column(String)
    username = Column(String)
    profession = Column(String)
    full_name = Column(String)
    phone_number = Column(String)
    status = Column(String)  # LEAD, VERIFICATION, INCOME_VERIFICATION, REGISTERED

    # Relationships
    documents = relationship('Document', back_populates='user', cascade='all, delete-orphan')
    balances = relationship('Balance', back_populates='user', cascade='all, delete-orphan')
    aggregators = relationship('Aggregator', back_populates='user', cascade='all, delete-orphan')
    support_topic = relationship("SupportTopic", uselist=False, back_populates="user")

class Document(Base):
    __tablename__ = 'documents'

    id = Column(Integer, primary_key=True)
    user_id = Column(Integer, ForeignKey('users.id'), nullable=False)
    created_at = Column(DateTime(timezone=True), server_default=func.now())
    document_type = Column(String, nullable=False)  # 'driver_licence', 'aggregator_verification', 'aggregator_income'
    status = Column(String, nullable=False, default='pending')  # 'pending', 'rejected', 'approved', 'error'
    aggregator_type = Column(String, nullable=True, default='none')  # 'Indrive', 'Yango', 'Uber', 'none'
    file_path = Column(String, nullable=False)

    # Relationship with User
    user = relationship('User', back_populates='documents')

class Balance(Base):
    __tablename__ = 'balances'

    id = Column(Integer, primary_key=True)
    user_id = Column(Integer, ForeignKey('users.id'), nullable=False)
    balance_value = Column(Float, default=0.0)
    created_at = Column(DateTime(timezone=True), server_default=func.now())
    updated_at = Column(DateTime(timezone=True), onupdate=func.now())

    # Relationship with User
    user = relationship('User', back_populates='balances')
    operations = relationship('BalanceOperation', back_populates='balance', cascade='all, delete-orphan')


class Aggregator(Base):
    __tablename__ = 'aggregators'

    id = Column(Integer, primary_key=True)
    user_id = Column(Integer, ForeignKey('users.id'), nullable=False)
    company_name = Column(String, nullable=False)
    identity_flag = Column(Boolean, default=False)
    income_verification_dates_json = Column('income_verification_dates', Text, default='[]')  # Store as JSON string

    user = relationship('User', back_populates='aggregators')

    @property
    def income_verification_dates(self):
        return json.loads(self.income_verification_dates_json)

    @income_verification_dates.setter
    def income_verification_dates(self, dates_list):
        self.income_verification_dates_json = json.dumps(dates_list)


class BalanceOperation(Base):
    __tablename__ = 'balance_operations'

    id = Column(Integer, primary_key=True)
    balance_id = Column(Integer, ForeignKey('balances.id'), nullable=False)
    user_id = Column(Integer, ForeignKey('users.id'), nullable=False)
    operation_type = Column(String)  # 'WELCOME_BONUS', 'EARNING', etc.
    value = Column(Float, default=0.0)
    created_at = Column(DateTime(timezone=True), server_default=func.now())

    # Relationships
    balance = relationship('Balance', back_populates='operations')
    user = relationship('User')

class Withdrawals(Base):
    __tablename__ = 'withdrawals'

    id = Column(Integer, primary_key=True)
    client_id = Column(Integer, ForeignKey('users.id'))
    created_at = Column(DateTime, default=datetime.now)
    value = Column(Float, default=0.0)
    status = Column(String)
    decision_date = Column(DateTime)
    closed_date = Column(DateTime)
    updated_at = Column(DateTime, onupdate=datetime.now)

    user = relationship("User")

class SupportTopic(Base):
    __tablename__ = 'support_topics'

    id = Column(Integer, primary_key=True)
    user_id = Column(Integer, ForeignKey('users.id'), unique=True)
    support_topic_id = Column(Integer)
    user_chat_id = Column(BigInteger)

    user = relationship("User", back_populates="support_topic")  

def init_db():
    Base.metadata.create_all(engine)



