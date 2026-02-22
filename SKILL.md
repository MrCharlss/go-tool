# Budget CLI Tool

You have access to a CLI tool called `budget` for tracking the user's monthly budget. Use it to record income/expenses, plan budgets, and compare planned vs actual spending.

The tool is located at: `~/Code/MrCharlss/GoTool/budget`

## Core Concepts

- **Transactions**: Actual income or expenses that happened (have a date).
- **Plans (Budgets)**: Planned amounts the user intends to spend or earn per category.
- **Periods**: The user plans on a weekly or bi-weekly basis within a month.
- **Summary**: Compares planned vs actual, showing the diff per category.

## Periods

The user organizes their budget by periods within a month. Always ask which period when the user sets a plan.

| Period | Days       | Description          |
|--------|------------|----------------------|
| `w1`   | 1–7        | Week 1               |
| `w2`   | 8–14       | Week 2               |
| `w3`   | 15–21      | Week 3               |
| `w4`   | 22–end     | Week 4               |
| `bw1`  | 1–15       | Bi-weekly period 1   |
| `bw2`  | 16–end     | Bi-weekly period 2   |
| `month`| all days   | Full month (default) |

When the user asks for a "full month" summary, use `--period month` — this aggregates plans from ALL periods.

## Commands

### Add a transaction (actual income or expense)

```sh
budget add --type <income|expense> --category <category> --amount <amount> [--description "<text>"] [--date <YYYY-MM-DD>]
```

- `--date` defaults to today if omitted.
- `--type` is required: `income` or `expense`.
- `--category` is required. Use consistent lowercase names (e.g., `food`, `rent`, `transport`, `salary`, `freelance`, `utilities`).
- `--description` is optional, for extra detail.

**Examples:**
```sh
budget add --type expense --category food --amount 25.50 --description "lunch with friends"
budget add --type income --category salary --amount 2500 --date 2026-02-01
budget add --type expense --category rent --amount 1500
```

### List transactions

```sh
budget list [--month <YYYY-MM>] [--type <income|expense>] [--category <category>] [--period <period>]
```

- Defaults to the current month.
- All filters are optional. Combine them to narrow results.

**Examples:**
```sh
budget list
budget list --month 2026-02 --period w1
budget list --type expense --category food
```

### Update a transaction

```sh
budget update --id <id> [--type <income|expense>] [--category <category>] [--amount <amount>] [--description "<text>"] [--date <YYYY-MM-DD>]
```

- `--id` is required. Only provide the flags you want to change.

**Example:**
```sh
budget update --id 3 --amount 1600 --description "rent increased"
```

### Delete a transaction

```sh
budget delete --id <id>
```

**Example:**
```sh
budget delete --id 5
```

### Set a planned budget

```sh
budget plan set --type <income|expense> --category <category> --amount <amount> [--period <period>] [--month <YYYY-MM>]
```

- `--period` defaults to `month`. Set it to plan on a weekly or bi-weekly basis.
- If a plan for the same month+period+category+type already exists, it is updated (upsert).

**Examples:**
```sh
budget plan set --type expense --category food --amount 100 --period w1 --month 2026-03
budget plan set --type expense --category food --amount 100 --period w2 --month 2026-03
budget plan set --type income --category salary --amount 2500 --period bw1
budget plan set --type expense --category rent --amount 1500 --period bw1
```

### List planned budgets

```sh
budget plan list [--month <YYYY-MM>] [--period <period>]
```

- Without `--period`, shows all plans for the month.

**Examples:**
```sh
budget plan list --month 2026-03
budget plan list --month 2026-03 --period w1
```

### Remove a planned budget

```sh
budget plan remove --id <id>
```

**Example:**
```sh
budget plan remove --id 2
```

### View summary (planned vs actual)

```sh
budget summary [--month <YYYY-MM>] [--period <period>]
```

- `--period` defaults to `month`, which aggregates planned amounts from ALL periods and shows all transactions for the month.
- Use a specific period (e.g., `--period w1`) to see only that period's plan and transactions.

**Examples:**
```sh
budget summary
budget summary --month 2026-02 --period w1
budget summary --month 2026-02 --period bw1
budget summary --month 2026-02
```

**Output format:**
```
Month: 2026-02 | Period: Full Month

Income:   planned=$5000.00  actual=$2500.00  diff=$-2500.00
Expenses: planned=$1700.00  actual=$1605.00  diff=$-95.00
Balance:  $895.00

Category  Planned   Actual    Diff
--------  -------   ------    ----
food      $200.00   $105.00   $-95.00
rent      $1500.00  $1500.00  $0.00
salary    $5000.00  $2500.00  $-2500.00
```

## Guidelines for the LLM

1. **Category names must be consistent.** Always use the same lowercase name for the same concept. If the user says "groceries" and you previously used `food`, ask which to use or stick with the established one.
2. **Always confirm before deleting.** When the user asks to delete a transaction or plan, list it first so they can verify.
3. **Use the right period.** If the user says "this week" or "next week", map it to `w1`–`w4` based on the current date. If they say "first half" or "second half", use `bw1`/`bw2`.
4. **Date format is YYYY-MM-DD** for transactions and **YYYY-MM** for months.
5. **Show the summary after changes** when the user adds, updates, or deletes transactions or plans so they can see the impact.
6. **Negative diff means under budget** (good for expenses, bad for income). Positive diff means over budget.
7. When the user says "how am I doing this month", run `budget summary` for the current month.
8. When the user sets up a new month's budget, help them plan each period systematically (e.g., all weeks or both bi-weekly periods).
