select 
    u.id as id,
    u.telegram_id as telegram_id,
    u.first_name as first_name,
    u.last_name as last_name,
    u.username as username,
    u.full_name as full_name,
    u.phone_number as phone_number,
    b.balance_value as balance,
    w.status as withdrawals_status,
    w.updated_at::DATE as withdrawals_updated_at,
    CASE 
        WHEN EXTRACT(DAY FROM now() - w.updated_at) > 7 AND w.status = 'done' 
        THEN EXTRACT(DAY FROM now() - w.updated_at) - 7
        ELSE 0
    END as debt_days
from users u
    left join balances b on u.id = b.user_id
    left join (
        WITH ranked_actions AS (
            SELECT client_id,
                status,
                updated_at,
                ROW_NUMBER() OVER (
                    PARTITION BY client_id
                    ORDER BY created_at DESC
                ) AS rn
            FROM withdrawals
        )
        SELECT client_id,
            status,
            updated_at
        FROM ranked_actions
        WHERE rn = 1
    ) w on w.client_id = b.user_id
where u.status = 'REGISTERED'
ORDER BY 
    case  w.status
        when 'done' then 1
        when 'pending' then 2
        when 'refund' then 3
        else 4
    end, w.updated_at asc