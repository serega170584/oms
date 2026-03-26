update dictionary_reasons
set provider = 'PROJECT-OMS'
where provider = 'PAYMENT'
  and code = 'PAYMENT_WAS_NOT_PASSED_PROBLEM_ON_CUSTOMERS_SIDE';