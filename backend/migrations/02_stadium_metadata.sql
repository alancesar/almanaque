-- Curated stadium attributes that FIFA's API returns as null across every
-- World Cup season (capacity, opening year, coordinates and photo).
--
-- Kept in a table of its own without a foreign key to stadium so Postgres's
-- docker-entrypoint-initdb.d can seed it before FIFA ingestion populates
-- stadium, and so fresh databases and integration tests retain the data
-- without re-applying a manual UPDATE patch.
--
-- Sources: openfootball/worldcup (2014-2026 tournament capacities and
-- coordinates) and Wikidata / Wikipedia / Wikimedia Commons (1930-2010 venues,
-- Arena Pantanal coordinates, opening years and photos).
CREATE TABLE stadium_metadata (
    stadium_id bigint NOT NULL,
    capacity bigint CHECK (capacity > 0),
    opened_year integer CHECK (opened_year BETWEEN 1850 AND 2100),
    latitude double precision CHECK (latitude BETWEEN -90 AND 90),
    longitude double precision CHECK (longitude BETWEEN -180 AND 180),
    photo_url text,
    CONSTRAINT stadium_metadata_pkey PRIMARY KEY (stadium_id),
    CONSTRAINT stadium_metadata_coords_pair CHECK ((latitude IS NULL) = (longitude IS NULL))
);

INSERT INTO stadium_metadata (stadium_id, capacity, opened_year, latitude, longitude, photo_url) VALUES
    -- Los Angeles Stadium (Los Angeles, USA; 2026)
    (400017978, 70000, 2020, 33.953000, -118.339000, 'https://commons.wikimedia.org/wiki/Special:FilePath/SoFi_Stadium_(51126606022).jpg?width=500'),
    -- Al Bayt Stadium (Al Khor, QAT; 2022)
    (400090319, 68895, 2021, 25.652222, 51.487778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Al_Bayt_Stadium.jpg?width=500'),
    -- Ahmad Bin Ali Stadium (Ar-Rayyan, QAT; 2022)
    (400090320, 45032, 2003, 25.329722, 51.342222, 'https://upload.wikimedia.org/wikipedia/en/thumb/4/4c/Ahmed-bin-Ali-Stadium.jpg/500px-Ahmed-bin-Ali-Stadium.jpg'),
    -- Al Thumama Stadium (Doha, QAT; 2022)
    (400090321, 44400, 2021, 25.235278, 51.532222, 'https://commons.wikimedia.org/wiki/Special:FilePath/2022_FIFA_World_Cup_at_Al_Thumama_Stadium.jpg?width=500'),
    -- Education City Stadium (Doha, QAT; 2022)
    (400090322, 44667, 2020, 25.310833, 51.424444, 'https://commons.wikimedia.org/wiki/Special:FilePath/2022_FIFA_World_Cup_Korea_Uruguay_01.jpg?width=500'),
    -- Lusail Stadium (Al Daayen, QAT; 2022)
    (400090323, 88966, 2022, 25.420861, 51.490389, 'https://commons.wikimedia.org/wiki/Special:FilePath/Br%C3%A9sil_vs_Serbie.jpg?width=500'),
    -- Stadium 974 (Doha, QAT; 2022)
    (400090324, 44089, 2021, 25.290000, 51.565000, 'https://upload.wikimedia.org/wikipedia/en/thumb/a/a8/Stadium_974_exterior.jpg/500px-Stadium_974_exterior.jpg'),
    -- Atlanta Stadium (Atlanta, USA; 2026)
    (400098290, 75000, 2017, 33.755556, -84.400000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mercedes_Benz_Stadium_time_lapse_capture_2017-08-13.jpg?width=500'),
    -- St. Jakob-Park (Basel, SUI; 1954)
    (400118956, 51500, 1954, 47.541389, 7.620000, 'https://commons.wikimedia.org/wiki/Special:FilePath/ETH-BIB-Basel,_St._Jakob,_Stadion,_Fussballspiel-LBS_H1-016082.tif?width=500'),
    -- Wembley Stadium (London, ENG; 1966)
    (400118965, 82000, 1923, 51.555556, -0.279722, 'https://commons.wikimedia.org/wiki/Special:FilePath/Old_Wembley_Stadium_(external_view).jpg?width=500'),
    -- Allianz Stadium (Turin, ITA; 1990)
    (400118967, 69295, 1990, 45.109561, 7.641261, 'https://commons.wikimedia.org/wiki/Special:FilePath/Torino,_Stadio_''Delle_Alpi'',_Mondiali_1990,_Brasile-Svezia_2-1.jpg?width=500'),
    -- Stade de France (Saint-Denis, FRA; 1998)
    (400118978, 81338, 1998, 48.924444, 2.360000, 'https://commons.wikimedia.org/wiki/Special:FilePath/StadeFranceNationsLeague2018.jpg?width=500'),
    -- Volksparkstadion (Hamburg, GER; 2006)
    (400118994, 57000, 1953, 53.586944, 9.898611, 'https://commons.wikimedia.org/wiki/Special:FilePath/RK_1009_9831_Volksparkstadion.jpg?width=500'),
    -- El Molinon (Gijón, ESP; 1982)
    (400119009, 29371, 1908, 43.536111, -5.637222, 'https://commons.wikimedia.org/wiki/Special:FilePath/Interior_de_El_Molin%C3%B3n.JPG?width=500'),
    -- Stadio Friuli (Udine, ITA; 1990)
    (400119012, 25312, 1976, 46.081603, 13.200136, 'https://commons.wikimedia.org/wiki/Special:FilePath/DaciArena.jpg?width=500'),
    -- Santiago Bernabeu (Madrid, ESP; 1982)
    (400119016, 83186, 1947, 40.453060, -3.688350, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Santiago_Bernab%C3%A9u_Madrid.jpg?width=500'),
    -- Stade de Toulouse (Toulouse, FRA; 1938/1998)
    (400119019, 33150, 1949, 43.583296, 1.434055, 'https://commons.wikimedia.org/wiki/Special:FilePath/StadiumToulouse3.JPG?width=500'),
    -- Gottlieb-Daimler-Stadion (Stuttgart, GER; 2006)
    (400119022, 60058, 1933, 48.792222, 9.231944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Blick_vom_Rotenberg_Stadion.jpg?width=500'),
    -- Fritz-Walter-Stadion (Kaiserslautern, GER; 2006)
    (400119023, 49780, 1920, 49.434444, 7.775833, 'https://commons.wikimedia.org/wiki/Special:FilePath/2025-03-07_FCK-SVE_(02).jpg?width=500'),
    -- Stadio Olimpico (Turin, ITA; 1934)
    (400119028, 28177, 1933, 45.041667, 7.650000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Olimpico_di_Torino.jpg?width=500'),
    -- Frankenstadion (Nuremberg, GER; 2006)
    (400119029, 50000, 1928, 49.426241, 11.125617, 'https://commons.wikimedia.org/wiki/Special:FilePath/EasyCredit-Stadion_Panorama_2012-04-11.jpg?width=500'),
    -- Estadio José Rico Pérez (Alicante, ESP; 1982)
    (400119033, 24704, 1974, 38.357222, -0.492500, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Jose_Rico_Perez.JPG?width=500'),
    -- Stadio Giuseppe Meazza (Milan, ITA; 1934/1990)
    (400119037, 75817, 1926, 45.478056, 9.123889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Meazza_2021_3.jpg?width=500'),
    -- Kaliningrad Stadium (Kaliningrad, RUS; 2018)
    (400119305, 33973, 2018, 54.698056, 20.533889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Kaliningrad_stadium_-_2018-04-07.jpg?width=500'),
    -- Luzhniki Stadium (Moscow, RUS; 2018)
    (400119306, 78011, 1956, 55.715833, 37.553611, 'https://commons.wikimedia.org/wiki/Special:FilePath/LuzhnikiStadium.jpg?width=500'),
    -- Ak Bars Arena (Kazan, RUS; 2018)
    (400119307, 42873, 2013, 55.821111, 49.160833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Closing_of_2013_Summer_Universiade_79.jpg?width=500'),
    -- Nizhny Novgorod Stadium (Nizhny Novgorod, RUS; 2018)
    (400119308, 43319, 2018, 56.337500, 43.963333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Nizhny_Novgorod_Stadium_asv2019-05.jpg?width=500'),
    -- Ekaterinburg Arena (Yekaterinburg, RUS; 2018)
    (400119309, 33061, 1957, 56.832500, 60.573611, 'https://commons.wikimedia.org/wiki/Special:FilePath/E-burg_asv2019-05_img22_Central_Stadium.jpg?width=500'),
    -- Spartak Stadium (Moscow, RUS; 2018)
    (400119310, 44190, 2014, 55.817861, 37.440250, 'https://commons.wikimedia.org/wiki/Special:FilePath/2017_Confederation_Cup_-_CHIAUS_-_Spartak_Stadium_Panorama.jpg?width=500'),
    -- Rostov Arena (Rostov-on-Don, RUS; 2018)
    (400119311, 43472, 2017, 47.209444, 39.737778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Rostov_Arena2018_(cropped).jpg?width=500'),
    -- Samara Arena (Samara, RUS; 2018)
    (400119312, 41970, 2018, 53.277778, 50.237222, 'https://commons.wikimedia.org/wiki/Special:FilePath/Samara_arena.png?width=500'),
    -- Mordovia Arena (Saransk, RUS; 2018)
    (400119313, 41685, 2018, 54.182778, 45.201389, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mordovia_Arena-2.jpg?width=500'),
    -- Fisht Olympic Stadium (Sochi, RUS; 2018)
    (400119314, 44287, 2014, 43.402222, 39.956111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sochi_adler_aerial_view_2018_23.jpg?width=500'),
    -- Saint Petersburg Stadium (Saint Petersburg, RUS; 2018)
    (400119315, 64468, 2017, 59.973056, 30.220556, 'https://commons.wikimedia.org/wiki/Special:FilePath/Gazprom_Arena_(2026-05-17)_-_0.jpg?width=500'),
    -- Volgograd Arena (Volgograd, RUS; 2018)
    (400119316, 43713, 2018, 48.734444, 44.548611, 'https://commons.wikimedia.org/wiki/Special:FilePath/Volgograd_arena_aerial_view_1.jpg?width=500'),
    -- Seattle Stadium (Seattle, USA; 2026)
    (400216606, 69000, 2002, 47.595278, -122.331667, 'https://commons.wikimedia.org/wiki/Special:FilePath/Qwest_Field_North.jpg?width=500'),
    -- Daejeon World Cup Stadium (Daejeon, KOR; 2002)
    (400221366, 42176, 2001, 36.365229, 127.325056, 'https://commons.wikimedia.org/wiki/Special:FilePath/20160114_150300_HDR.jpg?width=500'),
    -- Incheon Munhak Stadium (Incheon, KOR; 2002)
    (400221367, 52179, 2002, 37.434984, 126.690699, 'https://commons.wikimedia.org/wiki/Special:FilePath/Munhak_Stadium_Corner.jpg?width=500'),
    -- Jeju World Cup Stadium (Seogwipo-si, KOR; 2002)
    (400221368, 42256, 2001, 33.246212, 126.509361, 'https://commons.wikimedia.org/wiki/Special:FilePath/Jeju_World_Cup_Stadium,_Jeju_Island.jpg?width=500'),
    -- Jeonju World Cup Stadium (Jeonju-si, KOR; 2002)
    (400221369, 42477, 2001, 35.868071, 127.064480, 'https://commons.wikimedia.org/wiki/Special:FilePath/Jeonju_World_Cup_Stadium_2016.jpg?width=500'),
    -- Suwon World Cup Stadium (Suwon-si, KOR; 2002)
    (400221370, 43959, 2001, 37.286421, 127.036855, 'https://commons.wikimedia.org/wiki/Special:FilePath/Suwon_world_cup.JPG?width=500'),
    -- International Stadium Yokohama (Yokohama, JPN; 2002)
    (400221462, 72327, 1998, 35.510044, 139.606247, 'https://commons.wikimedia.org/wiki/Special:FilePath/Nissan_International_Stadium_Yokohama.jpg?width=500'),
    -- Estadio Mineirao (Belo Horizonte, BRA; 2014)
    (400221530, 58259, 1965, -19.865833, -43.970833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mineir%C3%A3o_A%C3%A9rea.jpg?width=500'),
    -- Estadio Beira-Rio (Porto Alegre, BRA; 2014)
    (400221531, 43394, 1969, -30.065614, -51.236086, 'https://commons.wikimedia.org/wiki/Special:FilePath/Beira-Rio-Stadium-Porto-Alegre-Brazil.jpg?width=500'),
    -- Maracanã - Estádio Jornalista Mário Filho (Rio de Janeiro, BRA; 1950/2014)
    (400221532, 74738, 1950, -22.912222, -43.230278, 'https://commons.wikimedia.org/wiki/Special:FilePath/Maracana_2022.jpg?width=500'),
    -- Fonte Nova Arena (Salvador, BRA; 2014)
    (400221533, 51708, 2013, -12.978611, -38.504167, 'https://commons.wikimedia.org/wiki/Special:FilePath/Salvador_aerea_arenafontenova.jpg?width=500'),
    -- Estadio Castelao (Fortaleza, BRA; 2014)
    (400221534, 60348, 1973, -3.807222, -38.522500, 'https://commons.wikimedia.org/wiki/Special:FilePath/Fortaleza_Arena.jpg?width=500'),
    -- Estadio das Dunas (Natal, BRA; 2014)
    (400221535, 39971, 2014, -5.826936, -35.212371, 'https://commons.wikimedia.org/wiki/Special:FilePath/Natal,_Brazil_-_Arena_das_Dunas.jpg?width=500'),
    -- Arena Pantanal (Cuiabá, BRA; 2014)
    (400221536, 41112, 2014, -15.604000, -56.121600, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arena_Pantanal.jpg?width=500'),
    -- Estádio Nacional Mané Garrincha (Brasília, BRA; 2014)
    (400221537, 69432, 1974, -15.783500, -47.899164, 'https://commons.wikimedia.org/wiki/Special:FilePath/Est%C3%A1dio_Nacional_de_Bras%C3%ADlia_2022.jpg?width=500'),
    -- Arena da Baixada (Curitiba, BRA; 2014)
    (400221538, 39631, 1914, -25.448333, -49.276944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arenadabaixada2.jpg?width=500'),
    -- Arena Amazonia (Manaus, BRA; 2014)
    (400221539, 40549, 2014, -3.083056, -60.028056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arena_Amaz%C3%B4nia_Manaus.jpg?width=500'),
    -- Arena Pernambuco (RECIFE, BRA; 2014)
    (400221540, 42583, 2013, -8.040556, -35.008333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sport_0(5)X(3)0_Santa_Cruz_-_Pernambucano_BetNacional_2024.jpg?width=500'),
    -- Neo Química Arena (São Paulo, BRA; 2014)
    (400221541, 63321, 2014, -23.545250, -46.474278, 'https://commons.wikimedia.org/wiki/Special:FilePath/ARENA_CORINTHIANS.jpg?width=500'),
    -- Free State Stadium (Mangaung, RSA; 2010)
    (400221618, 45158, 1955, -29.117222, 26.208889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Free_State_Stadium1.jpg?width=500'),
    -- Green Point Stadium (Cape Town, RSA; 2010)
    (400221619, 58309, 2009, -33.903461, 18.411153, 'https://commons.wikimedia.org/wiki/Special:FilePath/2011-02-06_14-57-32_South_Africa_-_Bakoven.jpg?width=500'),
    -- Ellis Park Stadium (Johannesburg, RSA; 2010)
    (400221620, 62567, 1928, -26.197500, 28.060833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Ellis_Park_Stadium.jpg?width=500'),
    -- Mbombela Stadium (Mbombela, RSA; 2010)
    (400221621, 43500, 2009, -25.461889, 30.929778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mbombela_Stadium_Aerial_View.jpg?width=500'),
    -- Peter Mokaba Stadium (Polokwane, RSA; 2010)
    (400221622, 41733, 2010, -23.924689, 29.468765, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mokaba_stadium_(4739619696).jpg?width=500'),
    -- Port Elizabeth Stadium (Gqeberha, RSA; 2010)
    (400221623, 42486, 2010, -33.937778, 25.598889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Nelson_Mandela_Stadium_in_Port_Elizabeth.jpg?width=500'),
    -- Loftus Versfeld Stadium (Pretoria, RSA; 2010)
    (400221624, 51762, 1906, -25.753189, 28.223014, 'https://commons.wikimedia.org/wiki/Special:FilePath/Loftus_Versfeld_Stadium.jpg?width=500'),
    -- Royal Bafokeng Sports Palace (Phokeng, RSA; 2010)
    (400221625, 42000, 1999, -25.578611, 27.160833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Royal_Bafokeng_Stadium,_Phokeng.jpg?width=500'),
    -- Durban Stadium (Durban, RSA; 2010)
    (400221626, 62760, 2009, -29.829000, 31.030300, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mabhida_Stadium.jpg?width=500'),
    -- Soccer City Stadium (Johannesburg, RSA; 2010)
    (400221627, 94736, 1989, -26.234806, 27.982378, 'https://commons.wikimedia.org/wiki/Special:FilePath/FIFA_World_Cup_2010_Argentina_South_Korea.jpg?width=500'),
    -- Olympiastadion (Berlin, GER; 2006)
    (400221701, 74475, 1936, 52.514722, 13.239444, 'https://commons.wikimedia.org/wiki/Special:FilePath/Olympiastadion_Berlin_2015.jpg?width=500'),
    -- Allianz Arena (Munich, GER; 2006)
    (400221702, 75024, 2005, 48.218775, 11.624753, 'https://commons.wikimedia.org/wiki/Special:FilePath/M%C3%BCnchen_-_Allianz-Arena_(Luftbild).jpg?width=500'),
    -- Zentralstadion (Leipzig, GER; 2006)
    (400221703, 42000, 1956, 51.345833, 12.348056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Leipzig_stadium.jpg?width=500'),
    -- Rhein Energie Stadium (Cologne, GER; 2006)
    (400221704, 46195, 1923, 50.933611, 6.875000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Drohnenaufnahme_RheinEnergieStadion_im_Sportpark_M%C3%BCngersdorf-0551.jpg?width=500'),
    -- Signal-Iduna-Park (Dortmund, GER; 2006)
    (400221705, 81359, 1974, 51.492500, 7.451667, 'https://commons.wikimedia.org/wiki/Special:FilePath/Signal_iduna_park_stadium_dortmund_6.jpg?width=500'),
    -- FIFA World Cup Stadium, Frankfurt (Frankfurt, GER; 2006)
    (400221706, 51500, 1925, 50.068611, 8.645278, 'https://commons.wikimedia.org/wiki/Special:FilePath/Frankfurt_stadium.jpg?width=500'),
    -- FIFA World Cup Stadium, Gelsenkirchen (Gelsenkirchen, GER; 2006)
    (400221707, 62271, 2001, 51.554503, 7.067589, 'https://commons.wikimedia.org/wiki/Special:FilePath/Gelsenkirchen_-_Schalker_Feld_-_AufSchalke_26_ies.jpg?width=500'),
    -- FIFA World Cup Stadium, Hanover (Hanover, GER; 2006)
    (400221708, 49000, 1954, 52.360000, 9.731111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Hanover_stadium.jpg?width=500'),
    -- Miyagi Stadium (Rifu, JPN; 2002)
    (400221780, 49133, 2000, 38.335392, 140.950419, 'https://commons.wikimedia.org/wiki/Special:FilePath/MiyagiStadium2007-4-29_cropped.jpg?width=500'),
    -- Kashima Soccer Stadium (Kashima, JPN; 2002)
    (400221781, 40728, 1993, 35.991744, 140.640525, 'https://commons.wikimedia.org/wiki/Special:FilePath/Kashima_Soccer_Stadium_1.jpg?width=500'),
    -- Niigata Stadium (Niigata, JPN; 2002)
    (400221782, 42300, 2001, 37.882500, 139.059167, 'https://commons.wikimedia.org/wiki/Special:FilePath/Bigswan080628.JPG?width=500'),
    -- Oita Stadium Big Eye (Oita, JPN; 2002)
    (400221783, 40000, 2001, 33.200556, 131.657500, 'https://commons.wikimedia.org/wiki/Special:FilePath/OitaStadium1.JPG?width=500'),
    -- Saitama Stadium (Saitama, JPN; 2002)
    (400221784, 63700, 2001, 35.903142, 139.717492, 'https://commons.wikimedia.org/wiki/Special:FilePath/Saitama_stadium2002-1.jpg?width=500'),
    -- Shizuoka Stadium Ecopa (Shizuoka, JPN; 2002)
    (400221785, 51349, 2001, 34.743222, 137.970503, 'https://commons.wikimedia.org/wiki/Special:FilePath/Ecopa030304.jpg?width=500'),
    -- Kobe Wing Stadium (Kobe, JPN; 2002)
    (400221786, 30132, 2001, 34.656667, 135.168889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Inside_View_of_Kobe_Wing_Stadium.jpg?width=500'),
    -- Seoul World Cup Stadium (Seoul, KOR; 2002)
    (400221787, 66806, 2001, 37.568230, 126.897243, 'https://commons.wikimedia.org/wiki/Special:FilePath/%EC%84%9C%EC%9A%B8%EC%9B%94%EB%93%9C%EC%BB%B5%EA%B2%BD%EA%B8%B0%EC%9E%A5.jpg?width=500'),
    -- Busan Asiad Main Stadium (Busan, KOR; 2002)
    (400221788, 53864, 2001, 35.190103, 129.058361, 'https://commons.wikimedia.org/wiki/Special:FilePath/BusanAsiadStadium.jpg?width=500'),
    -- Daegu World Cup Stadium (Daegu, KOR; 2002)
    (400221789, 68014, 2001, 35.829739, 128.690205, 'https://commons.wikimedia.org/wiki/Special:FilePath/Daegu_Stadium.JPG?width=500'),
    -- Gwangju World Cup Stadium (Gwangju, KOR; 2002)
    (400221790, 42880, 2001, 35.133727, 126.874914, 'https://commons.wikimedia.org/wiki/Special:FilePath/Gwangju_World_Cup_Stadium.jpg?width=500'),
    -- Sapporo Dome (Sapporo, JPN; 2002)
    (400221791, 40178, 2001, 43.015172, 141.409767, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sapporo_Dome_Hovering_Stage.jpg?width=500'),
    -- Munsu Football Stadium (Ulsan, KOR; 2002)
    (400221792, 44102, 2001, 35.535278, 129.259444, 'https://commons.wikimedia.org/wiki/Special:FilePath/Munsu_20121110_204310_5.jpg?width=500'),
    -- Osaka Nagai Stadium (Osaka, JPN; 2002)
    (400221793, 47853, 1964, 34.613889, 135.518333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Yammar_Stadium_Nagai.jpg?width=500'),
    -- Stade Vélodrome (Marseille, FRA; 1938/1998)
    (400221872, 67394, 1937, 43.269241, 5.394907, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_V%C3%A9lodrome_closeup.jpg?width=500'),
    -- Stade de la Mosson (Montpellier, FRA; 1998)
    (400221873, 32900, 1972, 43.620610, 3.812790, 'https://commons.wikimedia.org/wiki/Special:FilePath/Australie-Fidji.4.JPG?width=500'),
    -- Stade de Gerland (LYON, FRA; 1998)
    (400221874, 35029, 1926, 45.723770, 4.832250, 'https://commons.wikimedia.org/wiki/Special:FilePath/Matmut_stadium_de_gerland.jpg?width=500'),
    -- Stade Geoffroy-Guichard (Saint-Étienne, FRA; 1998)
    (400221875, 41965, 1931, 45.460749, 4.390171, 'https://commons.wikimedia.org/wiki/Special:FilePath/AS_Saint-%C3%89tienne_v_Olympique_Lyonnais,_10_November_2013.jpg?width=500'),
    -- Stade de la Beaujoire - Louis Fonteneau (Nantes, FRA; 1998)
    (400221876, 35318, 1984, 47.256100, -1.524660, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_de_la_Beaujoire.jpg?width=500'),
    -- Parc des Princes (Paris, FRA; 1938/1998)
    (400221877, 47930, 1972, 48.841450, 2.253050, 'https://commons.wikimedia.org/wiki/Special:FilePath/Paris_Parc_des_Princes_1.jpg?width=500'),
    -- Stade du Parc Lescure (Bordeaux, FRA; 1938/1998)
    (400221878, 33290, 1938, 44.829167, -0.598056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_Chaban-Delmas_Rugby.jpg?width=500'),
    -- Stade Felix Bollaert (LENS, FRA; 1998)
    (400221879, 38223, 1933, 50.432900, 2.814910, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_Bollaert_Delelis.JPG?width=500'),
    -- Soldier Field (Chicago, USA; 1994)
    (400221939, 63500, 1924, 41.862500, -87.616667, 'https://commons.wikimedia.org/wiki/Special:FilePath/Soldier_Field_during_Chicago_Bears_home_game_against_the_San_Francisco_49ers_on_October_29,_2006.jpg?width=500'),
    -- Pontiac Silverdome (Detroit, USA; 1994)
    (400221940, 82000, 1975, 42.645833, -83.255000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Silverdome_2.jpg?width=500'),
    -- Camping World Stadium (Orlando, USA; 1994)
    (400221941, 65438, 1936, 28.539167, -81.402778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Camping_World_Stadium.jpg?width=500'),
    -- Cotton Bowl (Dallas, USA; 1994)
    (400221942, 92100, 1930, 32.779722, -96.759722, 'https://commons.wikimedia.org/wiki/Special:FilePath/Cotton_Bowl.JPG?width=500'),
    -- RFK Stadium (Washington, USA; 1994)
    (400221943, 43500, 1961, 38.890000, -76.971944, 'https://commons.wikimedia.org/wiki/Special:FilePath/RFK_Stadium_aerial_photo,_looking_towards_Capitol,_1988.jpg?width=500'),
    -- Foxboro Stadium (Boston, USA; 1994)
    (400221944, 60292, 1971, 42.092700, -71.267442, 'https://commons.wikimedia.org/wiki/Special:FilePath/Foxborostade.png?width=500'),
    -- Rose Bowl Stadium (Pasadena, USA; 1994)
    (400221945, 92542, 1922, 34.161389, -118.167500, 'https://commons.wikimedia.org/wiki/Special:FilePath/2018.06.17_Over_the_Rose_Bowl,_Pasadena,_CA_USA_0039_(42855669451)_(cropped).jpg?width=500'),
    -- Giants Stadium (New Jersey, USA; 1994)
    (400221946, 80242, 1976, 40.813726, -74.074433, 'https://commons.wikimedia.org/wiki/Special:FilePath/Giants_Stadium_aerial.jpg?width=500'),
    -- Stanford Stadium (San Francisco, USA; 1994)
    (400221947, 50424, 2006, 37.434444, -122.161111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stanford_Stadium_new.jpg?width=500'),
    -- Comunale (Florence, ITA; 1990)
    (400222009, 43325, 1931, 43.780822, 11.282258, 'https://commons.wikimedia.org/wiki/Special:FilePath/Firenze,_stadio_artemio_franchi,_campo_da_gioco,_10,0.jpg?width=500'),
    -- Della Favorita (Palermo, ITA; 1990)
    (400222010, 36365, 1932, 38.152767, 13.342275, 'https://commons.wikimedia.org/wiki/Special:FilePath/Palermo_FC_v_US_Cremonese,_26_December_2023_01.jpg?width=500'),
    -- Stadio Renato Dall'Ara (Bologna, ITA; 1990)
    (400222011, 36462, 1927, 44.492200, 11.309800, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Dall''Ara_01-02-2020.jpg?width=500'),
    -- Stadio San Paolo (Naples, ITA; 1990)
    (400222012, 54726, 1959, 40.827967, 14.193008, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Maradona_Serie_A.jpg?width=500'),
    -- Sant Elia (Cagliari, ITA; 1990)
    (400222013, 16074, 1970, 39.199417, 9.134806, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Sant''Elia_closed_aerial_view.jpg?width=500'),
    -- Estadio Luigi Ferraris (Genoa, ITA; 1934/1990)
    (400222014, 33205, 1911, 44.416431, 8.952428, 'https://commons.wikimedia.org/wiki/Special:FilePath/Autumn_Nations_Series_''22-_Italia_vs_Sudafrica-954_(52519137176).jpg?width=500'),
    -- Stadio Olimpico (Rome, ITA; 1990)
    (400222015, 70634, 1953, 41.933889, 12.454722, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Olimpico_2024.jpg?width=500'),
    -- Stadio San Nicola (Bari, ITA; 1990)
    (400222016, 58270, 1990, 41.084736, 16.840072, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadiosannicola2023.jpg?width=500'),
    -- Marc Antonio Bentegodi (Verona, ITA; 1990)
    (400222017, 31045, 1963, 45.435356, 10.968647, 'https://commons.wikimedia.org/wiki/Special:FilePath/Italy_-_Verona_-_Stadio_Marcantonio_Bentegodi.jpg?width=500'),
    -- Tecnologico (Monterrey, MEX; 1986)
    (400222078, 36485, 1950, 25.652250, -100.286417, 'https://commons.wikimedia.org/wiki/Special:FilePath/ITESM_Estadio_Tecnologico.jpg?width=500'),
    -- Estadio Jalisco (Guadalajara, MEX; 1970/1986)
    (400222079, 63200, 1960, 20.705000, -103.328139, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Jalisco_06022022.jpg?width=500'),
    -- Estadio Cuauhtemoc (Puebla, MEX; 1970/1986)
    (400222080, 47417, 1968, 19.078056, -98.164444, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Cuauht%C3%A9moc,_Puebla.jpg?width=500'),
    -- Estadio Sergio León Chávez (Irapuato, MEX; 1986)
    (400222081, 32784, 1969, 20.684500, -101.356300, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_SLC_Irapuato.jpg?width=500'),
    -- Estadio Olímpico Universitario (Mexico City, MEX; 1986)
    (400222082, 83954, 1952, 19.331928, -99.192106, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Ol%C3%ADmpico_Universitario_-_2026_-_04.jpg?width=500'),
    -- Nou Camp - Estadio León (LEON, MEX; 1970/1986)
    (400222083, 27432, 1967, 21.115544, -101.657744, 'https://commons.wikimedia.org/wiki/Special:FilePath/EstadioLeon.jpg?width=500'),
    -- Mexico City Stadium (Mexico City, MEX; 1970/1986/2026)
    (400222084, 83000, 1966, 19.303056, -99.150556, 'https://commons.wikimedia.org/wiki/Special:FilePath/Vista_a%C3%A9rea_del_Estadio_Azteca_-_2026_-_02.jpg?width=500'),
    -- Tres de Marzo (Guadalajara, MEX; 1986)
    (400222085, 30015, 1971, 20.693889, -103.416111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Tecos_stadium.jpg?width=500'),
    -- Estadio La Corregidora (Santiago de Querétaro, MEX; 1986)
    (400222086, 35575, 1985, 20.577778, -100.366389, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_la_Corregidora.JPG?width=500'),
    -- Neza (Ciudad Nezahualcóyotl, MEX; 1986)
    (400222087, 20000, 1981, 19.405833, -98.986944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Neza_86_-_2026_-_05.jpg?width=500'),
    -- Estadio Toluca (Toluca, MEX; 1970/1986)
    (400222088, 21091, 1954, 19.287286, -99.666794, 'https://commons.wikimedia.org/wiki/Special:FilePath/B4GameTolChivas.JPG?width=500'),
    -- Estadio Universitario (San Nicolás de los Garza, MEX; 1986)
    (400222089, 45257, 1967, 25.722806, -100.312056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mexico_monterrey_San_Nicol%C3%A1s_de_los_Garza_Estadio_Universitario_1.JPG?width=500'),
    -- Carlos Tartiere (Oviedo, ESP; 1982)
    (400222152, 22000, 1932, 43.357910, -5.860820, 'https://commons.wikimedia.org/wiki/Special:FilePath/Viejo_Carlos_Tartiere,_2002_(9509311383).jpg?width=500'),
    -- Camp Nou (Barcelona, ESP; 1982)
    (400222153, 105000, 1957, 41.380833, 2.122778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Camp_Nou_aerial_(cropped).jpg?width=500'),
    -- Sarria (Barcelona, ESP; 1982)
    (400222154, 43667, 1922, 41.393056, 2.133333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sarri%C3%A0.jpg?width=500'),
    -- Nuevo Estadio (Elche, ESP; 1982)
    (400222155, 31388, 1976, 38.266944, -0.663333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Elche-Xerez.jpg?width=500'),
    -- Estadio Municipal de Balaídos (Vigo, ESP; 1982)
    (400222156, 24870, 1928, 42.211861, -8.740328, 'https://commons.wikimedia.org/wiki/Special:FilePath/Grada_R%C3%ADo.JPG?width=500'),
    -- Estadio La Rosaleda (Málaga, ESP; 1982)
    (400222157, 30778, 1941, 36.734092, -4.426422, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estado_de_la_Rosaleda_(M%C3%A1laga_C.F.).jpg?width=500'),
    -- Ramon Sanchez Pizjuan (Seville, ESP; 1982)
    (400222158, 43751, 1958, 37.383878, -5.970467, 'https://commons.wikimedia.org/wiki/Special:FilePath/2022-10-25_1_Estadio_Ram%C3%B3n_S%C3%A1nchez_Pizju%C3%A1n_(Sevilla_FC).jpg?width=500'),
    -- La Romareda (Zaragoza, ESP; 1982)
    (400222159, 33608, 1957, 41.636592, -0.901822, 'https://commons.wikimedia.org/wiki/Special:FilePath/Zaragoza_-_Estadio_de_La_Romareda_2.jpg?width=500'),
    -- Vicente Calderon (Madrid, ESP; 1982)
    (400222160, 54960, 1966, 40.401667, -3.720556, 'https://commons.wikimedia.org/wiki/Special:FilePath/Aprobado_el_nuevo_%C3%A1mbito_Mahou-Calder%C3%B3n_(01).jpg?width=500'),
    -- San Mames (Bilbao, ESP; 1982)
    (400222161, 40000, 1913, 43.264205, -2.949369, 'https://commons.wikimedia.org/wiki/Special:FilePath/San_mames_uefa.png?width=500'),
    -- Luis Casanova (Valencia, ESP; 1982)
    (400222162, 49430, 1923, 39.474722, -0.358333, 'https://commons.wikimedia.org/wiki/Special:FilePath/CAMP_DE_MESTALLA_GRADA_DE_LA_MAR_2014.JPG?width=500'),
    -- Jose Zorrilla (Valladolid, ESP; 1982)
    (400222163, 27618, 1982, 41.644444, -4.761111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Jos%C3%A9_Zorrilla_de_Valladolid_(noviembre_de_2019).jpg?width=500'),
    -- Estadio Benito Villamarin (Seville, ESP; 1982)
    (400222164, 60721, 1929, 37.356403, -5.981611, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Benito_Villamar%C3%ADn_2018001.jpg?width=500'),
    -- Estadio Municipal de Riazor (A Coruña, ESP; 1982)
    (400222165, 32490, 1944, 43.368667, -8.417372, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_de_Riazor.A_Corunha.Galiza.jpg?width=500'),
    -- Estadio Jose Amalfitani (Buenos Aires, ARG; 1978)
    (400222215, 50000, 1943, -34.635375, -58.520711, 'https://commons.wikimedia.org/wiki/Special:FilePath/Argentina_A_vs_Inglaterra_A_02.JPG?width=500'),
    -- Estadio Monumental (Buenos Aires, ARG; 1978)
    (400222216, 84567, 1938, -34.545278, -58.449722, 'https://commons.wikimedia.org/wiki/Special:FilePath/RiverPlateStadium.jpg?width=500'),
    -- Estadio Mario Alberto Kempes (Córdoba, ARG; 1978)
    (400222217, 60000, 1978, -31.368956, -64.246244, 'https://commons.wikimedia.org/wiki/Special:FilePath/Vista_a%C3%A9rea_del_Estadio_Mario_Alberto_Kempes,_C%C3%B3rdoba.jpg?width=500'),
    -- Estadio José María Minella (Mar del Plata, ARG; 1978)
    (400222219, 50180, 1978, -38.017944, -57.582333, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_minella_vista_aerea.jpg?width=500'),
    -- Arroyito - Estadio Dr. Lisandro de la Torre (Rosario, ARG; 1978)
    (400222220, 46000, 1926, -32.913997, -60.674567, 'https://commons.wikimedia.org/wiki/Special:FilePath/2009_Argentina-Brasil_en_el_Gigante.jpg?width=500'),
    -- Olympiastadion (BERLIN WEST, FRG; 1974)
    (400222264, 74475, 1936, 52.514722, 13.239444, 'https://commons.wikimedia.org/wiki/Special:FilePath/Olympiastadion_Berlin_2015.jpg?width=500'),
    -- Westfalenstadion (Dortmund, FRG; 1974)
    (400222265, 81359, 1974, 51.492500, 7.451667, 'https://commons.wikimedia.org/wiki/Special:FilePath/Signal_iduna_park_stadium_dortmund_6.jpg?width=500'),
    -- Rheinstadion (Düsseldorf, FRG; 1974)
    (400222266, 42500, 1925, 51.260278, 6.734167, 'https://commons.wikimedia.org/wiki/Special:FilePath/Altes_Rheinstadion.jpg?width=500'),
    -- Niedersachsenstadion (Hanover, FRG; 1974)
    (400222267, 49000, 1954, 52.360000, 9.731111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Hanover_stadium.jpg?width=500'),
    -- Waldstadion (Frankfurt, FRG; 1974)
    (400222268, 51500, 1925, 50.068611, 8.645278, 'https://commons.wikimedia.org/wiki/Special:FilePath/Frankfurt_stadium.jpg?width=500'),
    -- Olympiastadion (Munich, FRG; 1974)
    (400222269, 63118, 1972, 48.173056, 11.546667, 'https://commons.wikimedia.org/wiki/Special:FilePath/Blick_vom_Olympiaberg_auf_das_Olympiastadion.jpg?width=500'),
    -- Neckarstadion (Stuttgart, FRG; 1974)
    (400222270, 60058, 1933, 48.792222, 9.231944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Blick_vom_Rotenberg_Stadion.jpg?width=500'),
    -- Volksparkstadion (Hamburg, FRG; 1974)
    (400222271, 57000, 1953, 53.586944, 9.898611, 'https://commons.wikimedia.org/wiki/Special:FilePath/RK_1009_9831_Volksparkstadion.jpg?width=500'),
    -- Parkstadion (Gelsenkirchen, FRG; 1974)
    (400222272, 62008, 1973, 51.559368, 7.067835, 'https://commons.wikimedia.org/wiki/Special:FilePath/Parkstadion_1998-09-12.jpg?width=500'),
    -- Goodison Park (Liverpool, ENG; 1966)
    (400222344, 40157, 1892, 53.438889, -2.966389, 'https://commons.wikimedia.org/wiki/Special:FilePath/Liverpool_fc_everton_stadium.jpg?width=500'),
    -- Roker Park Ground (Sunderland, ENG; 1966)
    (400222345, 22500, 1898, 54.921300, -1.375481, 'https://commons.wikimedia.org/wiki/Special:FilePath/Roker_Park_August_1976.jpg?width=500'),
    -- Ayresome Park (Middlesbrough, ENG; 1966)
    (400222346, 26667, 1903, 54.564167, -1.246944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Ayresome_Park_in_1991_-_geograph.org.uk_-_2796728.jpg?width=500'),
    -- Old Trafford Stadium (Manchester, ENG; 1966)
    (400222347, 75731, 1910, 53.463056, -2.291389, 'https://commons.wikimedia.org/wiki/Special:FilePath/Old_Traford.jpg?width=500'),
    -- Villa Park (Birmingham, ENG; 1966)
    (400222348, 42640, 1897, 52.509167, -1.884722, 'https://commons.wikimedia.org/wiki/Special:FilePath/Birmingham_aston_villa_park_stadium.jpg?width=500'),
    -- White City (London, ENG; 1966)
    (400222349, 93000, 1908, 51.513619, -0.227400, 'https://commons.wikimedia.org/wiki/Special:FilePath/White_City_Stadium_1908.jpg?width=500'),
    -- Hillsborough (Sheffield, ENG; 1966)
    (400222350, 39732, 1899, 53.411389, -1.500556, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sheffield_wednesday_hillsborough_stadium.jpg?width=500'),
    -- Estadio Sausalito (Viña del Mar, CHI; 1962)
    (400222389, 21739, 1929, -33.014444, -71.535000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Sausalito_Everton_v_Uni%C3%B3n_La_Calera_20230716_03.jpg?width=500'),
    -- Estadio Nacional Julio Martínez Prádanos (Santiago, CHI; 1962)
    (400222390, 46190, 1938, -33.464444, -70.610556, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Nacional_-_A741105.jpg?width=500'),
    -- Carlos Dittborn (Arica, CHI; 1962)
    (400222391, 9956, 1962, -18.487500, -70.299167, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Carlos_Dittborn_de_Arica.jpg?width=500'),
    -- Estadio Braden Copper Co. (Rancagua, CHI; 1962)
    (400222392, 14087, 1947, -34.177778, -70.737500, 'https://commons.wikimedia.org/wiki/Special:FilePath/20250830_Estadio_Codelco_El_Teniente_2.jpg?width=500'),
    -- Orjans Vall (Halmstad, SWE; 1958)
    (400222432, 15500, 1922, 56.684167, 12.866389, 'https://commons.wikimedia.org/wiki/Special:FilePath/%C3%96rjans_Vall_Halmstads_BK_2023.jpg?width=500'),
    -- Olympia Stadium (Helsingborg, SWE; 1958)
    (400222433, 16000, 1898, 56.049444, 12.706944, 'https://commons.wikimedia.org/wiki/Special:FilePath/Olympiahelsingborg.jpg?width=500'),
    -- Ryavallen (Borås, SWE; 1958)
    (400222434, 19400, 1941, 57.735724, 12.934921, 'https://commons.wikimedia.org/wiki/Special:FilePath/Curve_and_Ryahallen_at_Ryavallen_January_2008.JPG?width=500'),
    -- Eyravallen (Örebro, SWE; 1958)
    (400222435, 12674, 1923, 59.266111, 15.223056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Behrn_Arena_2008.JPG?width=500'),
    -- Jarnvallen (Sandviken, SWE; 1958)
    (400222436, 7000, 1938, 60.608889, 16.773056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Jernvallen.jpg?width=500'),
    -- Idrottsparken (Norrköping, SWE; 1958)
    (400222437, 17234, 1904, 58.584167, 16.173056, 'https://commons.wikimedia.org/wiki/Special:FilePath/Nyaparken.jpg?width=500'),
    -- Nya Ullevi (Gothenburg, SWE; 1958)
    (400222438, 43000, 1958, 57.705833, 11.987222, 'https://commons.wikimedia.org/wiki/Special:FilePath/Ullevi_stadium_in_gothenburg_20060510.jpg?width=500'),
    -- Arosvallen (Västerås, SWE; 1958)
    (400222439, 10000, 1932, 59.620447, 16.541044, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arosvallen_G%C3%A5smyrevreten_V%C3%A4ster%C3%A5s.jpg?width=500'),
    -- Rasunda Stadium (Solna, SWE; 1958)
    (400222440, 36608, 1937, 59.362778, 17.996389, 'https://commons.wikimedia.org/wiki/Special:FilePath/R%C3%A5sunda_February_2013_01.jpg?width=500'),
    -- Malmo Stadion (Malmö, SWE; 1958)
    (400222441, 26500, 1958, 55.586111, 12.989167, 'https://commons.wikimedia.org/wiki/Special:FilePath/Sweden_malm%C3%B6_stadion_sweden.jpg?width=500'),
    -- Tunavallen (Eskilstuna, SWE; 1958)
    (400222442, 7800, 1924, 59.370667, 16.495000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Tunavallen_2011.jpg?width=500'),
    -- Rimnersvallen (Uddevalla, SWE; 1958)
    (400222443, 12000, 1923, 58.356667, 11.950000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Rimnersvallen.jpg?width=500'),
    -- Monterrey Stadium (Monterrey, MEX; 2026)
    (400238450, 53500, 2015, 25.669167, -100.244444, 'https://commons.wikimedia.org/wiki/Special:FilePath/Mexico_Guadalupe_Monterrey_Estadio_BBVA_Bancomer_fifa_world_cup_2026_6.JPG?width=500'),
    -- Estadio Centenario (Montevideo, URU; 1930)
    (400241840, 60235, 1930, -34.894444, -56.152778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Centenario_(vista_a%C3%A9rea).jpg?width=500'),
    -- Parque Central (Montevideo, URU; 1930)
    (400241848, 37000, 1947, -34.884500, -56.159000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Eliminatorias_Uruguay-Colombia_2021.jpg?width=500'),
    -- Toronto Stadium (Toronto, CAN; 2026)
    (400242032, 45000, 2007, 43.633333, -79.418611, 'https://commons.wikimedia.org/wiki/Special:FilePath/BMO_Field_in_2016.png?width=500'),
    -- Al Janoub Stadium (Al Wakrah, QAT; 2022)
    (400243184, 44325, 2019, 25.159778, 51.574083, 'https://commons.wikimedia.org/wiki/Special:FilePath/28_10_2019_Visita_ao_est%C3%A1dio_de_futebol_Al_Janoub_(48977932316).jpg?width=500'),
    -- Khalifa International Stadium (Ar-Rayyan, QAT; 2022)
    (400243212, 45857, 1976, 25.263611, 51.448056, 'https://upload.wikimedia.org/wikipedia/en/thumb/7/71/Khalifa-newStadium-Doha-2016-PTFE_roof.jpg/500px-Khalifa-newStadium-Doha-2016-PTFE_roof.jpg'),
    -- Stade de la Meinau (Strasbourg, FRA; 1938)
    (400243392, 26109, 1914, 48.559420, 7.757380, 'https://commons.wikimedia.org/wiki/Special:FilePath/La_Meinau_en_National.jpg?width=500'),
    -- Mendoza Stadium (Mendoza, ARG; 1978)
    (400245858, 42000, 1978, -32.889564, -68.879994, 'https://commons.wikimedia.org/wiki/Special:FilePath/Argentina_vs._Uruguay_-_Mendoza_2016.jpg?width=500'),
    -- Estádio Durival Britto e Silva (Curitiba, BRA; 1950)
    (400246149, 20000, 1947, -25.439444, -49.255833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Vila_panoramica.jpg?width=500'),
    -- Eucaliptos - Estádio Ildo Meneghetti (Porto Alegre, BRA; 1950)
    (400246150, 10000, 1931, -30.061667, -51.227222, 'https://commons.wikimedia.org/wiki/Special:FilePath/Est%C3%A1dioDosEucaliptos2012.jpg?width=500'),
    -- Ilha do Retiro (RECIFE, BRA; 1950)
    (400246151, 35020, 1937, -8.062889, -34.902889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Est%C3%A1dio_Ilha_do_Retiro_-_2.jpg?width=500'),
    -- Independencia - Estádio Raimundo Sampaio (Belo Horizonte, BRA; 1950)
    (400246152, 23018, 1950, -19.908333, -43.917778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arena_Independ%C3%AAncia_-_Atl%C3%A9tico_x_Fluminense.jpg?width=500'),
    -- Estádio do Pacaembu (São Paulo, BRA; 1950)
    (400246153, 37730, 1940, -23.548639, -46.665111, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Municipal_do_Pacaemb%C3%BA._-_panoramio.jpg?width=500'),
    -- Stade Olympique (Colombes, FRA; 1938)
    (400246195, 14000, 1907, 48.931450, 2.249610, 'https://commons.wikimedia.org/wiki/Special:FilePath/Netherlands_vs._Germany,_2024_Summer_Olympics_men''s_field_hockey,_2024-08-08_-_1.jpg?width=500'),
    -- Cavee Verte (Le Havre, FRA; 1938)
    (400246196, 16382, 1931, 49.501850, 0.171200, 'https://commons.wikimedia.org/wiki/Special:FilePath/StadeJules-DeschaseauxHACPSG2008.jpg?width=500'),
    -- Victor Boucquey (Lille, FRA; 1938)
    (400246197, 15000, 1902, 50.637500, 3.036111, 'https://commons.wikimedia.org/wiki/Special:FilePath/LilleOM-1937.jpg?width=500'),
    -- Velodrome Municipale (Reims, FRA; 1938)
    (400246198, 21684, 1935, 49.247160, 4.024780, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_Auguste-Delaune_2_Trib%C3%BCnen.JPG?width=500'),
    -- Fort Carree (Antibes, FRA; 1938)
    (400246199, 4000, 1912, 43.592210, 7.126030, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_du_Fort_Carr%C3%A9,_Antibes,_France.jpg?width=500'),
    -- Comunale di Cornaredo (Lugano, SUI; 1954)
    (400246231, 15000, 1951, 46.023611, 8.961667, 'https://commons.wikimedia.org/wiki/Special:FilePath/The_Stadio_Cornaredo_during_reconstruction.jpg?width=500'),
    -- Charmilles (Geneva, SUI; 1954)
    (400246232, 9250, 1930, 46.209100, 6.118200, 'https://commons.wikimedia.org/wiki/Special:FilePath/Ouches_oct_2008_(21).jpg?width=500'),
    -- La Pontaise (Lausanne, SUI; 1954)
    (400246233, 50000, 1904, 46.534000, 6.625000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stade_Olympique.jpg?width=500'),
    -- Wankdorf Stadion (Bern, SUI; 1954)
    (400246234, 64000, 1925, 46.962778, 7.465000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Jack_Metzger_%E2%80%93_Stadion_Wankdorf_1959_(Com_M08-0275-0002).jpg?width=500'),
    -- Hardturm (Zürich, SUI; 1954)
    (400246235, 17666, 1929, 47.393056, 8.504722, 'https://commons.wikimedia.org/wiki/Special:FilePath/Hardturm_retouched.jpg?width=500'),
    -- Pocitos (Montevideo, URU; 1930)
    (400246257, 15000, 1921, -34.905053, -56.156200, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_pocitos_partido_futbol_1921.jpg?width=500'),
    -- BC Place Vancouver (Vancouver, CAN; 2026)
    (400248370, 54000, 1983, 49.276667, -123.111944, 'https://commons.wikimedia.org/wiki/Special:FilePath/BC_Place_(Vancouver).jpg?width=500'),
    -- Philadelphia Stadium (Philadelphia, USA; 2026)
    (400248622, 69000, 2003, 39.900833, -75.167500, 'https://commons.wikimedia.org/wiki/Special:FilePath/Philly_(45).JPG?width=500'),
    -- Boston Stadium (Boston, USA; 2026)
    (400248623, 65000, 2002, 42.091000, -71.264000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Gillette_Stadium02.jpg?width=500'),
    -- Nazionale PNF (Rome, ITA; 1934)
    (400248678, 47300, 1911, 41.927222, 12.472222, 'https://commons.wikimedia.org/wiki/Special:FilePath/Roma_Stadio_Nazionale_1934.jpg?width=500'),
    -- Littorio (Trieste, ITA; 1934)
    (400248679, 8000, 1932, 45.623815, 13.794258, 'https://commons.wikimedia.org/wiki/Special:FilePath/StadiodelLittorio.jpg?width=500'),
    -- Littorale (Bologna, ITA; 1934)
    (400248680, 36462, 1927, 44.492200, 11.309800, 'https://commons.wikimedia.org/wiki/Special:FilePath/Stadio_Dall''Ara_01-02-2020.jpg?width=500'),
    -- Giorgio Ascarelli (Naples, ITA; 1934)
    (400248681, 40000, 1930, 40.859722, 14.293333, 'https://commons.wikimedia.org/wiki/Special:FilePath/StadioPartenopeo.jpg?width=500'),
    -- Giovanni Berta (Florence, ITA; 1934)
    (400248682, 43325, 1931, 43.780822, 11.282258, 'https://commons.wikimedia.org/wiki/Special:FilePath/Firenze,_stadio_artemio_franchi,_campo_da_gioco,_10,0.jpg?width=500'),
    -- Houston Stadium (Houston, USA; 2026)
    (400249385, 72000, 2002, 29.684722, -95.410833, 'https://commons.wikimedia.org/wiki/Special:FilePath/Reliantstadium.jpg?width=500'),
    -- Guadalajara Stadium (Guadalajara, MEX; 2026)
    (400252150, 48000, 2010, 20.681667, -103.462778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Estadio_Omnilife_Chivas.jpg?width=500'),
    -- Kansas City Stadium (Kansas City, USA; 2026)
    (400254717, 73000, 1972, 39.048889, -94.483889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Aerial_view_of_Arrowhead_Stadium_08-31-2013.jpg?width=500'),
    -- San Francisco Bay Area Stadium (San Francisco Bay Area, USA; 2026)
    (400257521, 71000, 2014, 37.403000, -121.970000, 'https://commons.wikimedia.org/wiki/Special:FilePath/Levi''s_Stadium_interior_1.jpg?width=500'),
    -- Miami Stadium (Miami, USA; 2026)
    (400257525, 65000, 1987, 25.958056, -80.238889, 'https://commons.wikimedia.org/wiki/Special:FilePath/Hard_Rock_Stadium_for_Super_Bowl_LIV_(49606707583).jpg?width=500'),
    -- Dallas Stadium (Dallas, USA; 2026)
    (400257526, 94000, 2009, 32.747778, -97.092778, 'https://commons.wikimedia.org/wiki/Special:FilePath/Arlington_June_2020_4_(AT%26T_Stadium).jpg?width=500'),
    -- New York/New Jersey Stadium (New Jersey, USA; 2026)
    (400257536, 82500, 2010, 40.813528, -74.074361, 'https://commons.wikimedia.org/wiki/Special:FilePath/New_Meadowlands_Stadium_Mezz_Corner.jpg?width=500')
ON CONFLICT (stadium_id) DO NOTHING;
