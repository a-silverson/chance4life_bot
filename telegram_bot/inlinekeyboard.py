from telegram import (
    Update, ReplyKeyboardMarkup, ReplyKeyboardRemove, ParseMode, ForumTopic, 
    InlineKeyboardMarkup, InlineKeyboardButton, File
)
from telegram.ext import Updater, CommandHandler, ConversationHandler, CallbackContext, CallbackQueryHandler
from telegram import Update, InlineKeyboardButton, InlineKeyboardMarkup
from telegram import InlineKeyboardButton, InlineKeyboardMarkup
from database import Session, User, Balance, BalanceOperation, Document, Aggregator, Withdrawals, SupportTopic, init_db
from sqlalchemy.sql import func, update as sql_update
import ast
from config import TELEGRAM_BOT_TOKEN, SUPPORT_CHAT_ID, WELCOME_BONUS, COMMISSION 
import datetime


def registered_fun(user_id):
    session = Session()

    # Проверяем, есть ли у пользователя баланс
    balance = session.query(Balance).filter_by(user_id=user_id).first()

    # Получаем текущий баланс
    total_balance = session.query(Balance).filter_by(user_id=user_id).first()

    # Проверяем, есть ли у пользователя активные выводы
    active_withdrawals = session.query(Withdrawals).filter(
        Withdrawals.client_id == user_id,
        Withdrawals.status.in_(['pending', 'done'])
    ).all()

    executed_withdrawals = session.query(Withdrawals).filter(
        Withdrawals.client_id == user_id,
        Withdrawals.status.in_(['done'])
    ).all()

    # Определяем, есть ли у пользователя долг
    has_debt = bool(executed_withdrawals)
    
    # Определяем доступность кнопки вывода
    can_withdraw = total_balance.balance_value > 0 and not active_withdrawals

    # Формируем клавиатуру
    reply_keyboard = [
        ['📝 Cómo funciona el servicio', 'ℹ️ Obtener información actual'],
        ['✉️ Contactar soporte', '🔄 Reiniciar Bot']
    ]

    if can_withdraw:
        withdraw_button = f'💸 Retirar fondos ({int(total_balance.balance_value)} PEN)'
        reply_keyboard.insert(0, [withdraw_button])

    if has_debt:
        return_funds_button = '📥 Devolver fondos'
        reply_keyboard.insert(0, [return_funds_button])

    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

    session.close()
    return 'Por favor, elige una opción:', markup


def InlineKeyboardHandler(update: Update, ctx: CallbackContext) -> None:
    query = update.callback_query
    query.answer()  
    query.edit_message_reply_markup(reply_markup=InlineKeyboardMarkup([]))
    subtopic_id = update.callback_query.message.message_thread_id

    session = Session()
    support_topic = session.query(SupportTopic).filter_by(support_topic_id=subtopic_id).first()
    user_id = support_topic.user_id
    user_chat_id =  support_topic.user_chat_id
    # session.close()
    data = ast.literal_eval(query.data)
    if data["dialog"] == "withdraw_request":
        print("approved dialog")
        if data["status"] == "approved":
            print("approved")
            ctx.bot.send_message(
                chat_id=SUPPORT_CHAT_ID, 
                message_thread_id=support_topic.support_topic_id,
                text="¡Muchas gracias por su reembolso! ¡Esperamos verle de nuevo pronto!"
            )
            session.query(Withdrawals).filter(Withdrawals.client_id == user_id , Withdrawals.status == "pending").update({"status": "done"})
            session.commit()
            ctx.bot.send_message(
                    chat_id=user_chat_id,
                    text="Su solicitud de vitndraval ha sido aprobada.")
            text, buttons = registered_fun(user_id)
            ctx.bot.send_message(chat_id=user_chat_id, text=text, reply_markup=buttons)
        elif data["status"] == "rejected":  
            print("rejected")  
            session = Session()     
            ctx.bot.send_message(
                chat_id=SUPPORT_CHAT_ID, 
                message_thread_id=support_topic.support_topic_id,
                text="La solicitud de retiro fue rechazada."
            )
            session.query(Withdrawals).filter(Withdrawals.client_id == user_id, Withdrawals.status == "pending").update({"status": "rejected"})
            session.commit()
            session.close()
            ctx.bot.send_message(chat_id=user_chat_id, text="Se ha restablecido tu solicitud de vitndraval.")
            text, buttons = registered_fun(user_id)
            ctx.bot.send_message(chat_id=user_chat_id, text=text, reply_markup=buttons)
    if data["dialog"] == "refund_chose":
        print("refund dialog")
        if data["status"] == "approved":
            print("approved")
            ctx.bot.send_message(
                chat_id=SUPPORT_CHAT_ID, 
                message_thread_id=support_topic.support_topic_id,
                text="La solicitud de retiro ha sido aprobada.."
            )
            ctx.bot.send_message(
                chat_id=user_chat_id, 
                text="¡Muchas gracias por su reembolso! ¡Esperamos verle de nuevo pronto!."
                )
            
            session.query(Withdrawals).filter(Withdrawals.client_id == user_id, Withdrawals.status == "done").update({"status": "refund"})
            session.query(Balance).filter(Balance.user_id == user_id).update({"balance_value": 150})
            session.commit()
            session.close()
            print("refund", user_id)
            text, buttons = registered_fun(user_id)
            ctx.bot.send_message(chat_id=user_chat_id, text=text, reply_markup=buttons)
        elif data["status"] == "rejected":
            print("rejected")
            session = Session()
            ctx.bot.send_message(
                chat_id=SUPPORT_CHAT_ID, 
                message_thread_id=support_topic.support_topic_id,
                text="La solicitud de retiro fue rechazada."
            )
            support_topic = session.query(SupportTopic).filter_by(support_topic_id=subtopic_id).first()
            ctx.bot.send_message(
                chat_id=user_chat_id, 
                text="Su solicitud de reembolso fue rechazada."
                )
            session.query(Withdrawals).filter(Withdrawals.client_id == user_id, Withdrawals.status == "done").update({"status": "rejected"})
            session.commit()
            session.close()
            text, buttons = registered_fun(user_id)
            ctx.bot.send_message(chat_id=user_chat_id, text=text, reply_markup=buttons)
        


