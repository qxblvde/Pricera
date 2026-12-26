INSERT INTO pricing_rules(id,name,type,priority,percentage,threshold,is_active)
SELECT '00000000-0000-0000-0000-000000000001','Low stock uplift','StockPressure',10,5,10,true
WHERE NOT EXISTS (SELECT 1 FROM pricing_rules);
INSERT INTO pricing_rules(id,name,type,priority,percentage,is_active)
SELECT '00000000-0000-0000-0000-000000000002','Competitive ceiling','CompetitorCap',20,2,true
WHERE NOT EXISTS (SELECT 1 FROM pricing_rules WHERE name='Competitive ceiling');
INSERT INTO pricing_rules(id,name,type,priority,percentage,is_active)
SELECT '00000000-0000-0000-0000-000000000003','Campaign discount','CampaignDiscount',30,7,true
WHERE NOT EXISTS (SELECT 1 FROM pricing_rules WHERE name='Campaign discount');
