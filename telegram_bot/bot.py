import logging
import re
import os
from datetime import datetime, timedelta
from turtle import up
from telegram import (
    Update, ReplyKeyboardMarkup, ReplyKeyboardRemove, ParseMode, ForumTopic, 
    InlineKeyboardMarkup, InlineKeyboardButton, File
)
from telegram.ext import (
    Updater, CommandHandler, MessageHandler, Filters,
    ConversationHandler, CallbackContext, CallbackQueryHandler
)
from config import TELEGRAM_BOT_TOKEN, SUPPORT_CHAT_ID, WELCOME_BONUS, COMMISSION 
from database import Session, User, Balance, BalanceOperation, Document, Aggregator, Withdrawals, SupportTopic, init_db
from sqlalchemy.sql import func
from inlinekeyboard import InlineKeyboardHandler

# Настраиваем логирование
logging.basicConfig(
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s',
    level=logging.INFO
)
logger = logging.getLogger(__name__)

# Определяем этапы разговора и состояния
(
    CHOOSING, ENTER_PROFESSION, TYPING_NAME,
    TYPING_PHONE, VERIFICATION_DRIVER, UPLOADING_PHOTO,
    REGISTERED, SUPPORT, ENTER_PROFESSION_ERROR, WITHDRAW_MENU, RETURN_FUNDS_MENU,
    INCOME_VERIFICATION, CHOOSE_AGGREGATOR, AGGREGATOR_VERIFICATION,
    AGGREGATOR_INCOME_VERIFICATION, WITHDRAW_FLOW, CONFIRM_WITHDRAWAL, RETURN_FUNDS_UPLOAD
) = range(18)

# Список профессий с эмодзи
PROFESSIONS = ['📦 Yo entrego', '🚖 Yo conduzco']

# Список агрегаторов с эмодзи
AGGREGATORS = ['🚕 Indrive', '🚕 Yango', '🚕 Uber']

# Папка для сохранения файлов
UPLOAD_FOLDER = 'data/uploads'

# Функция загрузки и сохранения изображения
def handle_file_upload(update: Update, context: CallbackContext, document_type: str, next_state: int):
    message = update.message

    # Инициализируем переменные
    file = None
    file_extension = None

    # Проверяем, является ли сообщение фото
    if message.photo:
        photo = message.photo[-1]

        # Проверка размера файла
        if photo.file_size > 5 * 1024 * 1024:
            update.message.reply_text('El tamaño de la imagen es demasiado grande. Por favor, sube un archivo de menos de 5 MB.')
            return next_state

        file = photo.get_file()
        file_extension = 'jpg'  # Фото сжимаются до JPEG

    # Проверяем, является ли сообщение документом
    elif message.document:
        doc = message.document

        # Проверка размера файла
        if doc.file_size > 5 * 1024 * 1024:
            update.message.reply_text('El tamaño del archivo es demasiado grande. Por favor, sube un archivo de menos de 5 MB.')
            return next_state

        # Проверка типа файла
        if doc.mime_type not in ['image/jpeg', 'image/png']:
            update.message.reply_text('Por favor, sube una imagen en formato JPEG o PNG.')
            return next_state

        file = doc.get_file()
        if doc.mime_type == 'image/png':
            file_extension = 'png'
        else:
            file_extension = 'jpg'
    else:
        update.message.reply_text('Por favor, sube una imagen.')
        return next_state

    # Убедимся, что директория для загрузок существует
    os.makedirs(UPLOAD_FOLDER, exist_ok=True)

    # Сохраняем файл
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()

    print("selected_aggregator", context.user_data.get('selected_aggregator', 'none'))
    # Создаем запись в таблице documents
    document_record = Document(
        user_id=user.id,
        document_type=document_type,
        status='approved',  # По умолчанию ставим approved
        aggregator_type=str(context.user_data.get('selected_aggregator', 'none')),
        file_path=''
    )
    session.add(document_record)
    session.commit()

    file_name = f'{user.telegram_id}_{document_record.id}_{document_type}.{file_extension}'
    file_path = os.path.join(UPLOAD_FOLDER, file_name)
    file.download(file_path)

    # Обновляем путь к файлу в документе
    document_record.file_path = file_path
    session.commit()
    session.close()

    return None  # Успешно обработали файл

def start(update: Update, context: CallbackContext) -> int:
    user = update.effective_user
    session = Session()
    db_user = session.query(User).filter_by(telegram_id=user.id).first()

    if not db_user:
        # Добавляем нового пользователя в базу данных
        db_user = User(
            telegram_id=user.id,
            first_name=user.first_name,
            last_name=user.last_name,
            username=user.username,
            status='LEAD'
        )
        session.add(db_user)
        session.commit()
        session.close()

        # Приветственное сообщение
        welcome_message = (
            '¡Hola! 👋\n\n'
            '¿Trabajas en taxis o entregas y quieres tener siempre un poco de dinero "en mano" 💰 para estar tranquilo? 😌 ¡Te ayudamos! '
            'Nuestro servicio proporciona dinero cada día: simplemente confirma tu trabajo en la aplicación y obtén acceso a la suma que necesites.\n\n'
            '¡Empieza ahora mismo — es fácil y conveniente! 🚀\n\n'
            'Si tienes alguna pregunta, ¡el bot siempre está listo para ayudar! 🤖'
        )

        # Кнопки выбора с эмодзи
        reply_keyboard = [['📝 Comenzar registro', '🚀 ¿Cómo funciona el servicio?']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

        update.message.reply_text(
            welcome_message,
            reply_markup=markup
        )
        return CHOOSING
    else:
        # Пользователь уже существует в базе, проверяем его статус
        status = db_user.status

        if status == 'LEAD':
            # Проверяем, какие данные уже заполнены, и перенаправляем на соответствующий шаг
            if not db_user.profession:
                session.close()
                return start_registration(update, context)
            elif not db_user.full_name:
                session.close()
                return ask_full_name(update, context)
            elif not db_user.phone_number:
                session.close()
                return ask_phone_number(update, context)
            else:
                # Если все данные заполнены, но статус не обновлен, обновляем статус
                db_user.status = 'VERIFICATION'
                session.commit()
                session.close()
                update.message.reply_text('¡Felicidades! 🎉 Has completado el registro preliminar con éxito.')
                return verification_driver(update, context)

        elif status == 'VERIFICATION':
            session.close()
            # Если пользователь в статусе VERIFICATION, переходим к загрузке водительского удостоверения
            return verification_driver(update, context)

        elif status == 'INCOME_VERIFICATION':
            session.close()
            # Если пользователь в статусе INCOME_VERIFICATION
            return income_verification(update, context)

        elif status == 'REGISTERED':
            session.close()
            # Если пользователь зарегистрирован, переходим к меню зарегистрированного пользователя
            update.message.reply_text('¡Bienvenido de nuevo!')
            return registered_menu(update, context)

def how_it_works(update: Update, context: CallbackContext) -> int:
    instruction_message = (
    '🔑 *Ingresa tus datos personales:*\n'
    'Primero, necesitas proporcionarnos tu *nombre completo* y *número de teléfono*\\. 📱\n\n'
    
    '🪪 *Sube una foto de tus documentos:*\n'
    'Necesitamos una *foto de tus derechos de conducir* para confirmar que eres conductor\\.\n\n'
    
    '🚕 *Elige tu agregador favorito:*\n'
    'Selecciona la *plataforma de transporte* en la que más trabajas, como *InDriver*, *Yango* o *Uber*\\.\n\n'
    
    '📈 *Confirma tus ingresos:*\n'
    'Sube un *screenshot de tus ingresos en la aplicación* para confirmar que trabajas y generas ingresos\\.\n'
)


    update.message.reply_text(
        instruction_message,
        parse_mode=ParseMode.MARKDOWN_V2
    )

    balance_message = (
    '💸 *Accede a tu balance:*\n\n'
    'Después de completar estos sencillos pasos, tendrás acceso a un *balance* que podrás retirar en tu monedero electrónico en cualquier momento\\.\n\n'
    '🎁 *El primer retiro es gratuito* para ti\\. Los siguientes tendrán una *tarifa fija*\\.\n'
)

    update.message.reply_text(
        balance_message,
        parse_mode=ParseMode.MARKDOWN_V2
    )

    # Возвращаемся к предыдущему состоянию или CHOOSING
    if 'state' in context.user_data:
        return context.user_data['state']
    else:
        reply_keyboard = [['📝 Comenzar registro', '🚀 ¿Cómo funciona el servicio?']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
        update.message.reply_text('Por favor, elige una opción:', reply_markup=markup)
        return CHOOSING
    
def how_it_works_1(update: Update, context: CallbackContext) -> int:
    instruction_message = (
        '📲 Realiza un registro sencillo, confirma tus ingresos en una de las aplicaciones de taxi donde trabajas y obtén acceso al dinero que podrás retirar en cualquier momento si lo necesitas. 💰\n\n'
        '🎁 Después del registro, tendrás disponible un bono de bienvenida que podrás tomar en cualquier momento y será gratuito para ti.\n\n'
        '💰 *Cada retiro posterior tiene una comisión de 10 PEN.*\n\n'
        '⏳ *Devuelve el monto a nuestro monedero electrónico al 7º día después del retiro.*\n\n'
        '😉 *Si te retrasas un poco, no pasa nada, solo asegúrate de devolverlo, no habrá penalización.*'
    )

    update.message.reply_text(
        instruction_message,
        parse_mode=ParseMode.MARKDOWN
    )
    return REGISTERED

def start_registration(update: Update, context: CallbackContext) -> int:
    # Предлагаем выбрать профессию с эмодзи
    reply_keyboard = [PROFESSIONS]
    markup = ReplyKeyboardMarkup(reply_keyboard, one_time_keyboard=True, resize_keyboard=True)
    update.message.reply_text(
        '¿Cuéntanos, a qué te dedicas?', reply_markup=markup
    )
    return ENTER_PROFESSION

def enter_profession(update: Update, context: CallbackContext) -> int:
    profession = update.message.text
    if profession == '📦 Yo entrego':
        # Выводим сообщение об ошибке
        error_message = (
            'Desafortunadamente, esta profesión aún no está disponible en nuestro servicio, ¡pero estamos trabajando activamente para lanzarla! ¡Gracias por tu paciencia!'
        )
        reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver al paso anterior']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
        update.message.reply_text(error_message, reply_markup=markup)
        return ENTER_PROFESSION_ERROR
    elif profession == '🚖 Yo conduzco':
        return save_profession(update, context, 'driver')
    else:
        update.message.reply_text('Por favor, elige una de las opciones disponibles.')
        return ENTER_PROFESSION

def enter_profession_error_choice(update: Update, context: CallbackContext) -> int:
    choice = update.message.text
    if choice == '✉️ Contactar soporte':
        context.user_data['state'] = ENTER_PROFESSION
        return support_message(update, context)
    elif choice == '🔙 Volver al paso anterior':
        return start_registration(update, context)
    else:
        update.message.reply_text('Por favor, elige una de las opciones disponibles.')
        return ENTER_PROFESSION_ERROR

def save_profession(update: Update, context: CallbackContext, profession: str) -> int:
    # Сохраняем профессию в базе данных
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    try:
        user.profession = profession
        session.commit()
    except Exception as e:
        logger.error(f"Error saving profession: {e}")
        update.message.reply_text('Ocurrió un error al guardar la profesión. Por favor, intenta nuevamente.')
        session.close()
        return ENTER_PROFESSION
    session.close()

    update.message.reply_text('¡Gracias! Pasemos al siguiente paso.')

    return ask_full_name(update, context)

def ask_full_name(update: Update, context: CallbackContext) -> int:
    # Предлагаем кнопку "✉️ Contactar soporte"
    reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver al paso anterior']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

    # Просим указать ФИО
    update.message.reply_text(
        '😊 ¡Conozcámonos primero! Por favor, indica tu nombre completo, por ejemplo, Pedro Leone.',
        reply_markup=markup
    )
    return TYPING_NAME

def received_name(update: Update, context: CallbackContext) -> int:
    full_name = update.message.text

    if full_name == '✉️ Contactar soporte':
        context.user_data['state'] = TYPING_NAME
        return support_message(update, context)

    # Упрощаем валидацию имени
    if len(full_name.strip()) == 0:
        update.message.reply_text('Por favor, ingresa tu nombre completo.')
        return TYPING_NAME

    # Сохраняем ФИО в базе данных
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    try:
        user.full_name = full_name
        session.commit()
    except Exception as e:
        logger.error(f"Error saving full_name: {e}")
        update.message.reply_text('Ocurrió un error al guardar tu nombre. Por favor, intenta nuevamente.')
        session.close()
        return TYPING_NAME
    session.close()

    update.message.reply_text('¡Encantado de conocerte! 😊 Sigamos adelante. 🚀')

    return ask_phone_number(update, context)

def ask_phone_number(update: Update, context: CallbackContext) -> int:
    # Предлагаем кнопку "✉️ Contactar soporte"
    reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver al paso anterior']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

    # Просим указать номер телефона (Перуанский формат)
    phone_message = (
        '📱 Por favor, indica tu número de teléfono (por ejemplo, +51987654321):\n\n'
        '⚠️ Asegúrate de que el número de teléfono corresponde al formato: +51 y nueve dígitos consecutivos, como en el ejemplo.\n\n'
        '💳 Ten en cuenta que el número de teléfono debe estar vinculado a una cuenta bancaria, ya que allí transferiremos el dinero.'
    )

    update.message.reply_text(
        phone_message,
        reply_markup=markup
    )
    return TYPING_PHONE

def received_phone(update: Update, context: CallbackContext) -> int:
    phone_number = update.message.text

    if phone_number == '✉️ Contactar soporte':
        context.user_data['state'] = TYPING_PHONE
        return support_message(update, context)

    # Проверяем формат перуанского номера телефона
    phone_number = phone_number.replace(" ", "").replace("-", "")
    if not re.fullmatch(r'\+51\d{9}', phone_number):
        update.message.reply_text('Por favor, ingresa el número de teléfono en el formato correcto, por ejemplo, +51987654321')
        return TYPING_PHONE

    # Сохраняем номер телефона в базе данных
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    try:
        user.phone_number = phone_number
        user.status = 'VERIFICATION'  # Переходим в статус VERIFICATION
        session.commit()
    except Exception as e:
        logger.error(f"Error saving phone_number: {e}")
        update.message.reply_text('Ocurrió un error al guardar el número de teléfono. Por favor, intenta nuevamente.')
        session.close()
        return TYPING_PHONE
    session.close()

    update.message.reply_text('¡Felicidades! 🎉 Has completado el registro preliminar con éxito.')

    return verification_driver(update, context)

def verification_driver(update: Update, context: CallbackContext) -> int:
    # Этап загрузки водительского удостоверения
    instruction_message = (
        'Ahora necesitamos confirmar que eres conductor. 🚗 Por favor, sube una foto de tu licencia de conducir como en el ejemplo.'
    )
    update.message.reply_text(instruction_message)

    # Отправляем пример изображения
    photo_path = 'images/driver_license_example.jpg'  # Путь к примеру водительского удостоверения
    try:
        with open(photo_path, 'rb') as photo_file:
            update.message.reply_photo(photo=photo_file)
    except FileNotFoundError:
        update.message.reply_text('El ejemplo de imagen no está disponible.')
        logger.error(f"Example image not found at {photo_path}")

    # Кнопки
    reply_keyboard = [['✉️ Contactar soporte']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
    update.message.reply_text('Por favor, sube una foto de tu licencia de conducir. 🪪', reply_markup=markup)

    return VERIFICATION_DRIVER

def upload_driver_license(update: Update, context: CallbackContext) -> int:
    result = handle_file_upload(update, context, 'driver_licence', VERIFICATION_DRIVER)
    if result is not None:
        return result  # Возвращаем состояние, если произошла ошибка

    # Остальной код функции остается без изменений
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    user.status = 'INCOME_VERIFICATION'
    session.commit()
    session.close()

    update.message.reply_text(
        '¡Imagen cargada exitosamente! ✅ Solo queda confirmar tus ingresos en una de las aplicaciones y comenzar a recibir dinero. 💰'
    )

    return income_verification(update, context)

def income_verification(update: Update, context: CallbackContext) -> int:
    # Этап выбора агрегатора
    message = 'Elige la aplicación en la que más trabajas (o simplemente tu favorita 😊):'
    # Кнопки с агрегаторами и эмодзи
    buttons = [[aggregator] for aggregator in AGGREGATORS]
    buttons.append(['✉️ Contactar soporte'])
    markup = ReplyKeyboardMarkup(buttons, resize_keyboard=True)
    update.message.reply_text(message, reply_markup=markup)

    # Создаем записи в таблице aggregators, если их еще нет
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    for aggregator_name in AGGREGATORS:
        # Убираем эмодзи для хранения в базе данных
        aggregator_clean_name = aggregator_name.replace('🚕 ', '')
        aggregator = session.query(Aggregator).filter_by(
            user_id=user.id,
            company_name=aggregator_clean_name
        ).first()
        if not aggregator:
            aggregator = Aggregator(
                user_id=user.id,
                company_name=aggregator_clean_name,
                identity_flag=False,
                income_verification_dates=[]  # Инициализируем пустым списком
            )
            session.add(aggregator)
    session.commit()
    session.close()

    return CHOOSE_AGGREGATOR

def choose_aggregator(update: Update, context: CallbackContext) -> int:
    selected_text = update.message.text
    if selected_text.startswith('🚕 '):
        selected_aggregator = selected_text.replace('🚕 ', '')
        context.user_data['selected_aggregator'] = selected_aggregator
        return aggregator_verification(update, context)
    elif selected_text == '✉️ Contactar soporte':
        context.user_data['state'] = CHOOSE_AGGREGATOR
        return support_message(update, context)
    else:
        update.message.reply_text('Por favor, elige un agregador de la lista.')
        return CHOOSE_AGGREGATOR

def aggregator_verification(update: Update, context: CallbackContext) -> int:
    selected_aggregator = context.user_data.get('selected_aggregator')
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()

    if not user:
        update.message.reply_text('Ocurrió un error. Usuario no encontrado.')
        session.close()
        return ConversationHandler.END

    aggregator = session.query(Aggregator).filter_by(
        user_id=user.id,
        company_name=selected_aggregator
    ).first()

    if not aggregator:
        update.message.reply_text('Ocurrió un error. Agregador no encontrado.')
        session.close()
        return ConversationHandler.END

    if aggregator.identity_flag:
        if aggregator.income_verification_dates:
            update.message.reply_text(
                'Si deseas actualizar tus ingresos, sube una nueva imagen que lo confirme.'
            )
            reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
            markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
            update.message.reply_text('Por favor, elige una opción:', reply_markup=markup)
            session.close()
            return AGGREGATOR_INCOME_VERIFICATION
        else:
            session.close()
            return aggregator_income_verification(update, context)
    else:
        # Выводим инструкцию по загрузке скриншота с подтверждением работы в агрегаторе
        instruction_message = (
            f'Por favor, confirma que trabajas en {selected_aggregator}. 📸 Sube una captura de pantalla de la aplicación que lo demuestre.'
        )
        update.message.reply_text(instruction_message)

        # Отправляем пример скриншота
        photo_path = f'images/{selected_aggregator.lower()}_verification_example.jpg'
        try:
            with open(photo_path, 'rb') as photo_file:
                update.message.reply_photo(photo=photo_file)
        except FileNotFoundError:
            update.message.reply_text('El ejemplo de imagen no está disponible.')
            logger.error(f"Example image not found at {photo_path}")

        reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
        update.message.reply_text('Por favor, sube una imagen.', reply_markup=markup)
        session.close()
        return AGGREGATOR_VERIFICATION

def upload_aggregator_verification(update: Update, context: CallbackContext) -> int:
    result = handle_file_upload(update, context, 'aggregator_verification', AGGREGATOR_VERIFICATION)
    if result is not None:
        return result  # Возвращаем состояние, если произошла ошибка

    # Остальной код функции остается без изменений
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    selected_aggregator = context.user_data.get('selected_aggregator')

    # Обновляем identity_flag в таблице aggregators
    aggregator = session.query(Aggregator).filter_by(
        user_id=user.id,
        company_name=selected_aggregator
    ).first()
    aggregator.identity_flag = True
    session.commit()
    session.close()

    update.message.reply_text(
        '¡Hurra! 🎉 Eres genial, ahora sabemos que trabajas en la aplicación.'
    )

    return aggregator_income_verification(update, context)

def aggregator_income_verification(update: Update, context: CallbackContext) -> int:
    selected_aggregator = context.user_data.get('selected_aggregator')
    session = Session()

    # Получаем объект пользователя
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    if not user:
        update.message.reply_text('Ocurrió un error. Usuario no encontrado.')
        session.close()
        return ConversationHandler.END

    aggregator = session.query(Aggregator).filter_by(
        user_id=user.id,
        company_name=selected_aggregator
    ).first()

    if not aggregator:
        update.message.reply_text('Ocurrió un error. Agregador no encontrado.')
        session.close()
        return ConversationHandler.END

    if not aggregator.identity_flag:
        update.message.reply_text(
            'Primero debes pasar la verificación del agregador.'
        )
        session.close()
        return aggregator_verification(update, context)
    session.close()

    instruction_message = (
        f'Sube tus ingresos desde tu aplicación {selected_aggregator}.'
    )
    update.message.reply_text(instruction_message)

    # Отправляем пример скриншота
    photo_path = f'images/{selected_aggregator.lower()}_income_example.jpg'
    try:
        with open(photo_path, 'rb') as photo_file:
            update.message.reply_photo(photo=photo_file)
    except FileNotFoundError:
        update.message.reply_text('El ejemplo de imagen no está disponible.')
        logger.error(f"Example image not found at {photo_path}")

    reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
    update.message.reply_text('Por favor, sube una imagen.', reply_markup=markup)
    return AGGREGATOR_INCOME_VERIFICATION

def upload_aggregator_income(update: Update, context: CallbackContext) -> int:
    result = handle_file_upload(update, context, 'aggregator_income', AGGREGATOR_INCOME_VERIFICATION)
    if result is not None:
        return result  # Возвращаем состояние, если произошла ошибка

    # Остальной код функции остается без изменений
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    selected_aggregator = context.user_data.get('selected_aggregator')

    # Обновляем income_verification_dates в таблице aggregators
    aggregator = session.query(Aggregator).filter_by(
        user_id=user.id,
        company_name=selected_aggregator
    ).first()
    income_dates = aggregator.income_verification_dates
    income_dates.append(datetime.now().isoformat())
    aggregator.income_verification_dates = income_dates
    session.commit()

    # Переводим пользователя в статус REGISTERED
    user.status = 'REGISTERED'
    session.commit()
    session.close()

    update.message.reply_text(
        '¡Imagen cargada exitosamente! ✅ Ahora estás registrado y puedes usar todas las funcionalidades de nuestro servicio. 🎉'
    )

    return registered_menu(update, context)

def support_message(update: Update, context: CallbackContext) -> int:
    if 'awaiting_support_message' not in context.user_data:
        reply_keyboard = [['🔙 Volver']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
        update.message.reply_text(
            'Por favor, escribe tu mensaje para soporte o presiona "🔙 Volver" para regresar:',
            reply_markup=markup
        )
        context.user_data['awaiting_support_message'] = True
        return SUPPORT
    else:
        message = update.message.text
        if message == '🔙 Volver':
            del context.user_data['awaiting_support_message']
            if 'state' in context.user_data:
                previous_state = context.user_data['state']
                del context.user_data['state']
                return previous_state
            else:
                return start(update, context)
        else:
            # Отправляем сообщение в топик поддержки
            user = update.effective_user
            user_chat_id = update.effective_chat.id
            support_chat_id = SUPPORT_CHAT_ID
            
            session = Session()
            db_user = session.query(User).filter_by(telegram_id=user.id).first()

            # Проверяем, существует ли уже запись в SupportTopic
            support_topic = session.query(SupportTopic).filter_by(user_id=db_user.id).first()

            print("effective chat", update.effective_chat)
            if support_topic is None:
                # Создаем новый топик
                topic_name = f"{db_user.full_name} ({db_user.telegram_id})"
                result = context.bot.createForumTopic(
                    chat_id=support_chat_id,
                    name=topic_name
                )
                message_thread_id = result.message_thread_id
                # Сохраняем в таблицу SupportTopic
                support_topic = SupportTopic(
                    user_id=db_user.id,
                    support_topic_id=message_thread_id,
                    user_chat_id=user_chat_id
                )
                print("Support Topic")
                print(support_topic.id)
                print(support_topic.support_topic_id)
                print(support_topic.user_chat_id)
                session.add(support_topic)
            else:
                # Обновляем user_chat_id, если пользователь уже создал топик
                session.query(SupportTopic).filter(SupportTopic.user_id == db_user.id).update({"user_chat_id": update.effective_chat.id})
                message_thread_id = support_topic.support_topic_id

            session.commit()
            session.close()
            


            user_message = (
                f"📩 *Nuevo mensaje de soporte:*\n\n"
                f"👤 *Usuario:* {user.full_name} "
                f"(@{user.username if user.username else 'sin username'} | ID: {user.id})\n"
                f"📝 *Mensaje:*\n{message}"
            )
            context.bot.send_message(
                chat_id=support_chat_id,
                text=user_message,
                parse_mode=ParseMode.MARKDOWN,
                message_thread_id=message_thread_id
            )
            update.message.reply_text('¡Gracias por tu mensaje! Nos pondremos en contacto contigo pronto.')
            del context.user_data['awaiting_support_message']
            return go_back_to_menu(update, context)
        
def create_support_topic(context: CallbackContext, chat_id: int, topic_name: str) -> int:
    result = context.bot.createForumTopic(
        chat_id=chat_id,
        name=topic_name
    )
    # Возвращаем идентификатор топика (message_thread_id)
    return result.message_thread_id


        
def go_back_to_menu(update: Update, context: CallbackContext) -> int:
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    status = user.status
    session.close()
    if status == 'LEAD':
        return start(update, context)
    elif status == 'VERIFICATION':
        return verification_driver(update, context)
    elif status == 'INCOME_VERIFICATION':
        return income_verification(update, context)
    elif status == 'REGISTERED':
        return registered_menu(update, context)
    else:
        return start(update, context)

    

def forward_to_user(update: Update, context: CallbackContext) -> None:
    message = update.message
    if message.reply_to_message:
        # Получаем message_thread_id
        message_thread_id = message.message_thread_id
        support_chat_id = SUPPORT_CHAT_ID

        # Поиск пользователя по support_topic_id
        session = Session()
        support_topic = session.query(SupportTopic).filter_by(support_topic_id=message_thread_id).first()
        

        if support_topic:
            user_id = support_topic.user.telegram_id
            session.close()
            # Отправляем сообщение пользователю
            context.bot.send_message(chat_id=user_id, text=f"✉️ Respuesta de soporte:\n\n{message.text}")
        else:
            session.close()
            context.bot.send_message(chat_id=message.chat_id, text="No se pudo encontrar el usuario correspondiente a este tema.")



def registered_menu(update: Update, context: CallbackContext) -> int:
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    user_id = user.id

    # Проверяем, есть ли у пользователя баланс
    balance = session.query(Balance).filter_by(user_id=user_id).first()
    if not balance:
        # Создаем баланс и добавляем WELCOME_BONUS
        balance = Balance(user_id=user_id, balance_value=WELCOME_BONUS)
        session.add(balance)
        session.commit()
        # Добавляем запись о зачислении бонуса
        bonus_operation = BalanceOperation(
            balance_id=balance.id,
            user_id = user_id,
            value=WELCOME_BONUS,
            operation_type='bonus',
            created_at=datetime.now()
        )
        session.add(bonus_operation)
        session.commit()

    # Получаем текущий баланс
    total_balance = get_current_balance(session, user_id)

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
    can_withdraw = total_balance > 0 and not active_withdrawals

    # Формируем клавиатуру
    reply_keyboard = [
        ['📝 Cómo funciona el servicio', 'ℹ️ Obtener información actual'],
        ['✉️ Contactar soporte', '🔄 Reiniciar Bot']
    ]

    if can_withdraw:
        withdraw_button = f'💸 Retirar fondos ({int(total_balance)} PEN)'
        reply_keyboard.insert(0, [withdraw_button])

    if has_debt:
        return_funds_button = '📥 Devolver fondos'
        reply_keyboard.insert(0, [return_funds_button])

    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

# Выводим приветственные сообщения
    if context.user_data.get('just_registered'):
        update.message.reply_text(
            '¡Imagen cargada exitosamente! ✅ Ahora estás registrado y puedes usar todas las funcionalidades de nuestro servicio. 🎉'
        )
        # Выводим информацию о пользователе
        send_user_info(update, context)
        context.user_data['just_registered'] = False

    update.message.reply_text('Por favor, elige una opción:', reply_markup=markup)
    session.close()
    return REGISTERED

def return_funds_instruction(update: Update, context: CallbackContext) -> int:
    # Получаем текущий долг
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    total_withdrawn = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'done'
    ).scalar() or 0
    total_refunded = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'refund'
    ).scalar() or 0
    withdrawal_fee = 0 if total_refunded == 0 else COMMISSION
    current_debt = 0 if total_withdrawn == 0 else  total_withdrawn + withdrawal_fee
    session.close()

    # Сообщение с инструкцией
    instruction_message = (
        '📥 *Cómo devolver los fondos*\n\n'
        f'💵 *Monto a devolver:* {int(current_debt)} PEN\n\n'
        'Por favor, realiza una transferencia a nuestro monedero YAPE:\n\n'
        '*Número de YAPE:* +51999999999\n'
        '*Nombre:* Nombre del receptor\n\n'
        'Después de realizar la transferencia, por favor sube una captura de pantalla como comprobante.'
    )

    # Клавиатура
    reply_keyboard = [
        ['✉️ Contactar soporte', '🔙 Volver'],
        ['✅ Ya devolví los fondos']
    ]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

    update.message.reply_text(
        instruction_message,
        parse_mode=ParseMode.MARKDOWN,
        reply_markup=markup
    )

    return RETURN_FUNDS_MENU

def return_funds_choice(update: Update, context: CallbackContext) -> int:
    choice = update.message.text
    if choice == '✅ Ya devolví los fondos':
        # Просим пользователя загрузить скриншот
        reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

        update.message.reply_text(
            '📲 Por favor, sube una captura de pantalla que confirme la transacción.',
            reply_markup=markup
        )
        return RETURN_FUNDS_UPLOAD
    elif choice == '🔙 Volver':
        return registered_menu(update, context)
    elif choice == '✉️ Contactar soporte':
        context.user_data['state'] = RETURN_FUNDS_MENU
        return support_message(update, context)
    else:
        update.message.reply_text('Por favor, elige una opción válida.')
        return RETURN_FUNDS_MENU

def process_return_confirmation(update: Update, context: CallbackContext) -> int:
    if update.message.photo or update.message.document:
        # Отправляем скриншот в чат поддержки
        user = update.effective_user
        support_chat_id = SUPPORT_CHAT_ID

        session = Session()
        db_user = session.query(User).filter_by(telegram_id=user.id).first()

        # Получаем support_topic_id из таблицы SupportTopic
        support_topic = session.query(SupportTopic).filter_by(user_id=db_user.id).first()

        if support_topic is None:
            # Создаем новый топик
            topic_name = f"{db_user.full_name} ({db_user.telegram_id})"
            result = context.bot.createForumTopic(
                chat_id=support_chat_id,
                name=topic_name
            )
            message_thread_id = result.message_thread_id

            # Сохраняем в таблицу SupportTopic
            support_topic = SupportTopic(
                user_id=db_user.id,
                support_topic_id=message_thread_id,
                user_chat_id = update.bot.get_chat(user.id).id
            )
            session.add(support_topic)
        else:
            session.query(SupportTopic).filter(SupportTopic.user_id == db_user.id).update({"user_chat_id": update.effective_chat.id})
            message_thread_id = support_topic.support_topic_id

        session.commit()
        session.close()

        # Подготавливаем сообщение
        confirmation_message = (
            f"📥 *El usuario ha enviado una confirmación de devolución de fondos.*\n\n"
            f"👤 *Usuario:* {user.full_name} "
            f"(@{user.username if user.username else 'sin username'} | ID: {user.id})"
        )
        refund_choise_approved = {
            "dialog": "refund_chose",
            "status": "approved",
        }
        refund_choise_rejected = {
            "dialog": "refund_chose",
            "status": "rejected",
        }
        keyboard = [
            [
                InlineKeyboardButton("Aprobar", callback_data=str(refund_choise_approved)),
                InlineKeyboardButton("Rechazar", callback_data=str(refund_choise_rejected)),
            ],
         ]
        # Отправляем сообщение в чат поддержки
        context.bot.send_message(
            chat_id=support_chat_id,
            text=confirmation_message,
            parse_mode=ParseMode.MARKDOWN,
            message_thread_id=message_thread_id,
            reply_markup=InlineKeyboardMarkup(keyboard)
        )

        # Пересылаем скриншот
        if update.message.photo:
            context.bot.send_photo(
                chat_id=support_chat_id,
                photo=update.message.photo[-1].file_id,
                message_thread_id=message_thread_id
            )
        elif update.message.document:
            context.bot.send_document(
                chat_id=support_chat_id,
                document=update.message.document.file_id,
                message_thread_id=message_thread_id
            )

        # Благодарим пользователя и возвращаем на главный экран
        
        

        reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
        markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

        update.message.reply_text(
            '¡Gracias por devolver los fondos! 🙏\n\n'
            'Revisaremos tu comprobante y nos pondremos en contacto contigo pronto. ⏳\n\n'
            'Por favor, espera un momento, ya que el proceso de revisión puede tardar hasta 1 día.'
            'No te preocupes, ¡te responderemos! 😊',
            reply_markup=markup
        )

        return registered_menu(update, context)
    else:
        update.message.reply_text('Por favor, sube una imagen o documento como comprobante.')
        return RETURN_FUNDS_UPLOAD



def registered_choice(update: Update, context: CallbackContext) -> int:
    choice = update.message.text
    #update.message.reply_text('12345')
    if choice.startswith('💸 Retirar fondos'):
        return withdraw_money_instruction(update, context)
    elif choice == '📥 Devolver fondos':
        return return_funds_instruction(update, context)
    elif choice == '📝 Cómo funciona el servicio':
        return how_it_works_1(update, context)
    elif choice == 'ℹ️ Obtener información actual':
        return send_user_info(update, context)
    elif choice == '✉️ Contactar soporte':
        context.user_data['state'] = REGISTERED
        return support_message(update, context)
    elif choice == '🔄 Reiniciar Bot':
        return start(update, context)
    else:
        update.message.reply_text('No te entendimos. Por favor, elige una opción de las disponibles.')
        return REGISTERED

def send_user_info(update: Update, context: CallbackContext) -> int:
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()

    # Получаем информацию о балансе
    total_balance = get_current_balance(session, user.id)

    # Получаем необходимые данные
    full_name = user.full_name
    phone_number = user.phone_number
    profession = user.profession

    # Получаем список подключенных агрегаторов с identity_flag = True
    aggregators = session.query(Aggregator).filter_by(user_id=user.id, identity_flag=True).all()
    aggregator_list = ''
    for aggregator in aggregators:
        aggregator_list += f"✅ {aggregator.company_name}\n"

    # Получаем текущий долг (общая сумма выводов в статусе 'done' минус возвраты)
    total_withdrawn = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'done'
    ).scalar() or 0

    # TODO: Вычислить сумму возвратов (пока считаем, что возвратов нет)
    total_refunded = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'refund'
    ).scalar() or 0

    # Определяем комиссию за снятие (15 PEN, если были успешные выводы)
    withdrawal_fee = 0 if total_refunded == 0 else COMMISSION

    current_debt = 0 if total_withdrawn == 0 else  total_withdrawn + withdrawal_fee

    
    

    # Проверяем статус последней заявки на вывод
    last_withdrawal = session.query(Withdrawals).filter_by(client_id=user.id).order_by(Withdrawals.created_at.desc()).first()
    additional_message = ''
    if last_withdrawal:
        if last_withdrawal.status == 'pending':
            additional_message = '\n\n⏳ *Tu solicitud de retiro está en revisión.*\nPuedes escribir a soporte para conocer su estado.'
        elif last_withdrawal.status == 'rejected':
            additional_message = '\n\n❌ *Tu última solicitud de retiro fue rechazada.*\nPor favor, contacta a soporte para conocer la razón y vuelve a intentarlo.'
        elif last_withdrawal.status == 'done':
            #update.message.reply_text('axax')
            return_date = (last_withdrawal.created_at + timedelta(days=8)).replace(hour=0, minute=0, second=0, microsecond=0)
           #return_date = (last_withdrawal.created_at + timedelta(days=7)).strftime('%d.%m.%Y')
            additional_message = f'\n\n💡 *Tienes un retiro activo que debes devolver antes del* *{return_date}*.'
        elif last_withdrawal.status == 'refund':
            additional_message = '\n\n✅ *Tu devolución ha sido recibida exitosamente!*\n¡Gracias por usar nuestro servicio!\nEsperamos tu nueva solicitud.'

    session.close()

    # Формируем сообщение
    profession_display = 'Taxista' if profession == 'driver' else 'Mensajero'

    user_info_message = (
        f"👤 *Tu perfil*\n\n"
        f"**Nombre:** {full_name}\n"
        f"**Teléfono:** {phone_number}\n"
        f"**Profesión:** {profession_display}\n"
        f"**Agregadores conectados:**\n{aggregator_list if aggregator_list else 'No hay agregadores conectados.'}\n"
        f"💰 **Saldo disponible para retiro:** {int(total_balance)} PEN\n"
        f"💸 **Comisión por retiro:** {withdrawal_fee} PEN\n"
        f"💳 **Deuda actual:** {int(current_debt)} PEN"
        f"{additional_message}\n\n"
        "Si necesitas actualizar la información, contáctanos."
    )

    update.message.reply_text(
        user_info_message,
        parse_mode=ParseMode.MARKDOWN
    )


    return REGISTERED

def get_current_balance(session, user_id):
    balance = session.query(Balance).filter_by(user_id=user_id).first()
    if balance:
        total_balance = balance.balance_value
        return total_balance
    else:
        return 0.0

def withdraw_money_instruction(update: Update, context: CallbackContext) -> int:
    # Убираем ненужные кнопки
    reply_keyboard = [['✉️ Contactar soporte', '🔙 Volver']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)
    
    instruction_message = (
        'Para retirar fondos, por favor proporciona *el nombre de tu monedero (YAPE o PLIN) electrónico* y *el número de teléfono vinculado* en un solo mensaje.\n\n'
        'Por ejemplo:\n'
        '`YAPE\n'
        '+51999848455\n`'
    )
    update.message.reply_text(
        instruction_message,
        parse_mode=ParseMode.MARKDOWN,
        reply_markup=markup
    )

    return WITHDRAW_FLOW

def process_withdraw_request(update: Update, context: CallbackContext) -> int:
    # Сохраняем введенные данные в user_data
    context.user_data['withdraw_details'] = update.message.text

    # Предлагаем подтвердить или вернуться
    reply_keyboard = [['✅ ENVIAR SOLICITUD', '🔙 Volver']]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)

    confirmation_message = (
        'Por favor, revisa los datos ingresados:\n\n'
        f'{update.message.text}\n\n'
        'Si todo es correcto, presiona *ENVIAR SOLICITUD*.'
    )
    update.message.reply_text(
        confirmation_message,
        parse_mode=ParseMode.MARKDOWN,
        reply_markup=markup
    )

    return CONFIRM_WITHDRAWAL

def confirm_withdrawal(update: Update, context: CallbackContext) -> int:
    choice = update.message.text
    if choice == '✅ ENVIAR SOLICITUD':
        
        user = update.effective_user
        
        session = Session()

        db_user = session.query(User).filter_by(telegram_id=user.id).first()
        
        
        # Получаем текущий баланс
        total_balance = get_current_balance(session, db_user.id)

        if total_balance <= 0:
            update.message.reply_text('Actualmente no tienes fondos disponibles para retirar.')
            session.close()
            return registered_menu(update, context)

        # Сохраняем запрос на вывод в базе данных
        print("Сохраняем запрос на вывод в базе данных", db_user.id)
        withdrawal = Withdrawals(
            client_id=db_user.id,
            created_at=datetime.now(),
            value=total_balance,
            status='pending',
            updated_at=datetime.now()
        )
        session.add(withdrawal)
        session.commit()

        # Обнуляем баланс пользователя
        balance = session.query(Balance).filter_by(user_id=db_user.id).first()
        balance.balance_value = 0
        session.commit()

        # Отправляем сообщения в чат поддержки
        support_chat_id = SUPPORT_CHAT_ID

        # Получаем support_topic_id из таблицы SupportTopic
        support_topic = session.query(SupportTopic).filter_by(user_id=db_user.id).first()
        


        if support_topic is None:
            # Создаем новый топик
            topic_name = f"{db_user.full_name} ({db_user.telegram_id})"
            result = context.bot.createForumTopic(
                chat_id=support_chat_id,
                name=topic_name
            )
            message_thread_id = result.message_thread_id

            # Сохраняем в таблицу SupportTopic
            support_topic = SupportTopic(
                user_id=db_user.id,
                support_topic_id=message_thread_id,
                user_chat_id=update.effective_chat.id
            )
            session.add(support_topic)
        else:
            session.query(SupportTopic).filter(SupportTopic.user_id == db_user.id).update({"user_chat_id": update.effective_chat.id})
            # session.update(support_topic).where(support_topic.user_id == db_user.id).values(user_chat_id=update.effective_chat.id)
            message_thread_id = support_topic.support_topic_id

        session.commit()
        

        

        # Первое сообщение с данными для вывода
        withdraw_message = (
            f"💸 *Nuevo retiro solicitado*\n\n"
            f"👤 *Usuario:* {db_user.full_name} "
            f"(@{user.username if user.username else 'sin username'} | ID: {db_user.telegram_id})\n"
            f"💰 *Cantidad:* {withdrawal.value} PEN\n"
            f"📝 *Detalles de pago:*\n{context.user_data['withdraw_details']}"
        )
        withdraw_request_approved = {
            "dialog": "withdraw_request",
            "status": "approved",
        }
        withdraw_request_rejected = {
            "dialog": "withdraw_request",
            "status": "rejected",
        }
        keyboard = [
        [
            InlineKeyboardButton("Aprobar", callback_data=str(withdraw_request_approved)),
            InlineKeyboardButton("Rechazar", callback_data=str(withdraw_request_rejected)),
        ],
    ]

        reply_markup = InlineKeyboardMarkup(keyboard)
        context.bot.send_message(
            chat_id=support_chat_id,
            text=withdraw_message,
            parse_mode=ParseMode.MARKDOWN,
            message_thread_id=message_thread_id,
            reply_markup=reply_markup,
        )

        # Второе сообщение о подтверждении
        confirmation_message = (
            f"✅ *El usuario ha confirmado el retiro.*"
        )
        context.bot.send_message(
            chat_id=support_chat_id,
            text=confirmation_message,
            parse_mode=ParseMode.MARKDOWN,
            message_thread_id=message_thread_id
        )

        # Подтверждаем клиенту
        update.message.reply_text(
            '✅ Tu solicitud ha sido recibida y será procesada pronto. ¡Gracias!'
        )

        session.close()
        return registered_menu(update, context)
    elif choice == '🔙 Volver':
        session.close()
        return withdraw_money_instruction(update, context)
    else:
        session.close()
        update.message.reply_text('Por favor, elige una opción válida.')
        return CONFIRM_WITHDRAWAL

def return_funds_instruction(update: Update, context: CallbackContext) -> int:
    # Получаем текущий долг
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    total_withdrawn = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'done'
    ).scalar() or 0
    total_refunded = session.query(func.sum(Withdrawals.value)).filter(
        Withdrawals.client_id == user.id,
        Withdrawals.status == 'refund'
    ).scalar() or 0

    # Определяем комиссию
    withdrawal_fee = 0 if total_refunded == 0 else COMMISSION

    # Расчёт текущего долга
    current_debt = 0 if total_withdrawn == 0 else  total_withdrawn + withdrawal_fee

    session.close()


    instruction_message = (
        '📥 *¡Es hora de devolver los fondos!* 💪\n\n'
        f'💰 *Monto prestado:* {int(total_withdrawn)} PEN\n'
        f'💸 *Comisión:* {withdrawal_fee} PEN\n'
        f'🔢 *Total a devolver:* {int(current_debt)} PEN\n\n'
        'Por favor, realiza una transferencia a nuestro monedero YAPE:\n\n'
        '🏦 *Número YAPE or PLIN:* `999848455`\n'
        '👤 *Nombre:* Gladys Nohelia Rios\n\n'
        'Después de realizar la transferencia, sube una captura de pantalla como comprobante. 📸\n\n'
        '¡Gracias por usar nuestro servicio y devolver los fondos a tiempo! 🥳\n'
        'Si tienes alguna duda, no dudes en contactarnos. 😊'
    )

    # Клавиатура
    reply_keyboard = [
        ['✉️ Contactar soporte', '🔙 Volver'],
        ['✅ Ya devolví los fondos']
    ]
    markup = ReplyKeyboardMarkup(reply_keyboard, resize_keyboard=True)


    update.message.reply_text(
        instruction_message,
        parse_mode=ParseMode.MARKDOWN,
        reply_markup=markup
    )

    
    return RETURN_FUNDS_MENU

def fallback_handler(update: Update, context: CallbackContext) -> int:
    # Общий обработчик для неожиданных сообщений
    update.message.reply_text(f"Received unexpected input: {update.message.text}")
    update.message.reply_text('No te entendimos. Por favor, elige una opción de las disponibles.')
    # Возвращаем пользователя к меню в зависимости от статуса
    session = Session()
    user = session.query(User).filter_by(telegram_id=update.effective_user.id).first()
    status = user.status
    session.close()
    if status == 'LEAD':
        return start(update, context)
    elif status == 'VERIFICATION':
        return verification_driver(update, context)
    elif status == 'INCOME_VERIFICATION':
        return income_verification(update, context)
    elif status == 'REGISTERED':
        return registered_menu(update, context)
    else:
        return start(update, context)

def cancel(update: Update, context: CallbackContext) -> int:
    update.message.reply_text(
        'Acción cancelada. Si deseas comenzar de nuevo, envía /start.', reply_markup=ReplyKeyboardRemove()
    )
    return ConversationHandler.END

def main():
    # Инициализируем базу данных
    init_db()

    # Создаем объект Updater и передаем ему токен бота
    updater = Updater(TELEGRAM_BOT_TOKEN, use_context=True)

    # Получаем диспетчер для регистрации обработчиков
    dispatcher = updater.dispatcher

    # Определяем обработчики разговоров
    conv_handler = ConversationHandler(
        entry_points=[CommandHandler('start', start)],
        states={
            CHOOSING: [
                MessageHandler(Filters.regex('^🚀 ¿Cómo funciona el servicio\\?$'), how_it_works), # en:
                MessageHandler(Filters.regex('^📝 Comenzar registro$'), start_registration),
                MessageHandler(Filters.all, fallback_handler),
            ],
            ENTER_PROFESSION: [
                MessageHandler(Filters.regex('^(📦 Yo entrego|🚖 Yo conduzco)$'), enter_profession),
                MessageHandler(Filters.all, fallback_handler),
            ],
            ENTER_PROFESSION_ERROR: [
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), enter_profession_error_choice),
                MessageHandler(Filters.regex('^🔙 Volver al paso anterior$'), enter_profession_error_choice),
                MessageHandler(Filters.all, fallback_handler),
            ],
            TYPING_NAME: [
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), enter_profession_error_choice),
                MessageHandler(Filters.regex('^🔙 Volver al paso anterior$'), enter_profession_error_choice),
                MessageHandler(Filters.text & ~Filters.command, received_name),
                MessageHandler(Filters.all, fallback_handler),
            ],
            TYPING_PHONE: [
                MessageHandler(Filters.regex('^🔙 Volver al paso anterior$'), enter_profession_error_choice),
                MessageHandler(Filters.text & ~Filters.command, received_phone),
                MessageHandler(Filters.all, fallback_handler),
            ],
            VERIFICATION_DRIVER: [
                MessageHandler(Filters.photo | Filters.document, upload_driver_license),
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), support_message),
                MessageHandler(Filters.regex('^🔄 Obtener estado de verificación$'), verification_driver),
                MessageHandler(Filters.all, fallback_handler),
            ],
            INCOME_VERIFICATION: [
                MessageHandler(Filters.regex('^(🚕 Indrive|🚕 Yango|🚕 Uber|✉️ Contactar soporte)$'), choose_aggregator),
                MessageHandler(Filters.all, fallback_handler),
            ],
            CHOOSE_AGGREGATOR: [
                MessageHandler(Filters.regex('^(🚕 Indrive|🚕 Yango|🚕 Uber)$'), choose_aggregator),
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), support_message),
                MessageHandler(Filters.all, fallback_handler),
            ],
            AGGREGATOR_VERIFICATION: [
                MessageHandler(Filters.photo | Filters.document, upload_aggregator_verification),
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), support_message),
                MessageHandler(Filters.regex('^🔙 Volver$'), income_verification),
                MessageHandler(Filters.all, fallback_handler),
            ],
            AGGREGATOR_INCOME_VERIFICATION: [
                MessageHandler(Filters.photo | Filters.document, upload_aggregator_income),
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), support_message),
                MessageHandler(Filters.regex('^🔙 Volver$'), income_verification),
                MessageHandler(Filters.all, fallback_handler),
            ],
            REGISTERED: [
                MessageHandler(Filters.regex('^📝 Cómo funciona el servicio$'), how_it_works_1),
                MessageHandler(
                Filters.regex('^(💸 Retirar fondos.*|📥 Devolver fondos|ℹ️ Obtener información actual|✉️ Contactar soporte|🔄 Reiniciar Bot)$'),
                registered_choice
            ),
    MessageHandler(Filters.all, fallback_handler),
]
,
  RETURN_FUNDS_MENU: [
            MessageHandler(
                Filters.regex('^(✅ Ya devolví los fondos|🔙 Volver|✉️ Contactar soporte)$'),
                return_funds_choice
            ),
            MessageHandler(Filters.all, fallback_handler),
        ],
        RETURN_FUNDS_UPLOAD: [
            MessageHandler(
                Filters.photo | Filters.document,
                process_return_confirmation
            ),
            MessageHandler(Filters.regex('^(✉️ Contactar soporte|🔙 Volver)$'), return_funds_choice),
            MessageHandler(Filters.all, fallback_handler),
        ],
            WITHDRAW_FLOW: [
                MessageHandler(Filters.regex('^✉️ Contactar soporte$'), support_message),
                #MessageHandler(Filters.text & ~Filters.command, process_withdraw_request),
                MessageHandler(Filters.regex('^🔙 Volver$'), registered_menu),
                MessageHandler(Filters.text & ~Filters.command, process_withdraw_request),
                MessageHandler(Filters.all, fallback_handler),
            ],
            CONFIRM_WITHDRAWAL: [
                MessageHandler(Filters.regex('^(✅ ENVIAR SOLICITUD|🔙 Volver)$'), confirm_withdrawal),
                MessageHandler(Filters.all, fallback_handler),
            ],
            SUPPORT: [
                MessageHandler(Filters.text & ~Filters.command, support_message),
                MessageHandler(Filters.all, fallback_handler),
            ],
        },
        fallbacks=[CommandHandler('cancel', cancel)],
        allow_reentry=True
    )

    # Обработчик сообщений из чата поддержки
    support_chat_handler = MessageHandler(
        Filters.chat(chat_id=SUPPORT_CHAT_ID) & Filters.text & ~Filters.command,
        forward_to_user
    )
    dispatcher.add_handler(support_chat_handler)

    # Регистрируем обработчики
    dispatcher.add_handler(conv_handler)

    dispatcher.add_handler(CallbackQueryHandler(InlineKeyboardHandler))

    # Запускаем бота
    updater.start_polling()

    # Останавливаем бота при прерывании скрипта
    updater.idle()

if __name__ == '__main__':
    main()

