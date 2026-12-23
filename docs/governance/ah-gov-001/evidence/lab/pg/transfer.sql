SELECT lab.transfer(:scenario, 1, :client_id + 1,
  CASE WHEN :client_id + 1 <= 25 THEN 2 ELSE 1 END);
