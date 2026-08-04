DELETE FROM restaurant_staff_grades AS grade
WHERE (grade.id = grade.restaurant_id || '_grade_bartender'
    OR grade.id = grade.restaurant_id || '_grade_stockkeeper')
  AND NOT EXISTS (
    SELECT 1
    FROM restaurant_staff AS staff
    WHERE staff.restaurant_id = grade.restaurant_id
      AND staff.grade_id = grade.id
  );

DELETE FROM restaurant_roles AS role
WHERE (role.id = role.restaurant_id || '_role_cashier'
    OR role.id = role.restaurant_id || '_role_stockkeeper'
    OR role.id = role.restaurant_id || '_role_bartender')
  AND NOT EXISTS (
    SELECT 1
    FROM restaurant_staff AS staff
    WHERE staff.role_id = role.id
  );
