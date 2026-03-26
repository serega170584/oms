update dictionary_reasons
set provider = 'PAYMENT'
where provider = 'PROJECT-OMS'
  and code = 'PAYMENT_WAS_NOT_PASSED_PROBLEM_ON_CUSTOMERS_SIDE';